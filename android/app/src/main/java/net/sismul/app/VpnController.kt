package net.sismul.app

import android.content.Context
import com.wireguard.android.backend.GoBackend
import com.wireguard.android.backend.Tunnel
import com.wireguard.config.Config
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONArray
import org.json.JSONObject
import java.net.DatagramPacket
import java.net.DatagramSocket
import java.net.InetAddress

enum class Phase { OFF, CONNECTING, ON, ERROR }

data class VpnUi(
    val phase: Phase = Phase.OFF,
    val regionId: String? = null,
    val regionName: String? = null,
    val handshakeAgoSec: Long? = null,
    val rxBytes: Long = 0,
    val txBytes: Long = 0,
    val note: String? = null,
)

/**
 * Owns the single WireGuard tunnel. Configs for the chosen region and for the
 * fallback region are fetched once and kept in app-private storage, so connecting
 * later needs one tap and no server. If the chosen region stops answering, traffic
 * moves to the fallback region (Auckland, or another region when Auckland is chosen).
 */
class VpnController(context: Context) {
    private val app = context.applicationContext
    private val prefs = app.getSharedPreferences("sismulnet", Context.MODE_PRIVATE)
    private val backend = GoBackend(app)
    private val api = Api(BuildConfig.SERVER)
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private val tunnel = object : Tunnel {
        override fun getName() = "sismulnet"
        override fun onStateChange(newState: Tunnel.State) {
            // Ignore the down/up of our own region switch; react when Android stops the VPN.
            if (newState == Tunnel.State.DOWN && !switching && _ui.value.phase != Phase.CONNECTING) {
                monitor?.cancel()
                _ui.value = VpnUi(regionId = _ui.value.regionId, regionName = _ui.value.regionName)
            }
        }
    }
    private val _ui = MutableStateFlow(VpnUi())
    val ui: StateFlow<VpnUi> = _ui
    private var monitor: Job? = null
    private var upSince = 0L
    @Volatile private var switching = false
    private var gateway: InetAddress? = null
    private var probingSince = 0L

    // ---- account and region storage ----

    val cookie: String? get() = prefs.getString("cookie", null)
    val email: String? get() = prefs.getString("email", null)
    var selectedRegion: String?
        get() = prefs.getString("region", null)
        set(v) = prefs.edit().putString("region", v).apply()

    fun regions(): List<Region> = runCatching {
        val a = JSONArray(prefs.getString("regions", "[]"))
        (0 until a.length()).map {
            val o = a.getJSONObject(it)
            Region(o.getString("id"), o.getString("name"), o.getString("state"), o.getBoolean("accepting"))
        }
    }.getOrDefault(emptyList())

    suspend fun signIn(email: String, password: String) = withContext(Dispatchers.IO) {
        val c = api.login(email, password)
        prefs.edit().putString("cookie", c).putString("email", email).apply()
        refreshRegions()
    }

    /** Refreshes the region list; keeps the cached list when offline. */
    suspend fun refreshRegions(): List<Region> = withContext(Dispatchers.IO) {
        val c = cookie ?: throw SignedOut()
        val s = try {
            api.session(c)
        } catch (e: SignedOut) {
            prefs.edit().remove("cookie").apply()
            throw e
        }
        val a = JSONArray()
        s.regions.forEach { a.put(JSONObject().put("id", it.id).put("name", it.name).put("state", it.state).put("accepting", it.accepting)) }
        prefs.edit().putString("regions", a.toString()).apply()
        s.regions
    }

    suspend fun signOut() {
        disconnect()
        prefs.edit().clear().apply()
    }

    /** Forgets the stored configs; the next connect creates new devices. */
    suspend fun resetDevices() {
        disconnect()
        val e = prefs.edit()
        prefs.all.keys.filter { it.startsWith("config_") }.forEach { e.remove(it) }
        e.apply()
    }

    fun fallbackFor(primary: String): Region? {
        val others = regions().filter { it.id != primary }
        return others.firstOrNull { it.id == "akl-1" } ?: others.firstOrNull()
    }

    private fun regionName(id: String) = regions().firstOrNull { it.id == id }?.name ?: id

    // ---- tunnel ----

    suspend fun connect(primary: String) = withContext(Dispatchers.IO) {
        _ui.value = VpnUi(Phase.CONNECTING, primary, regionName(primary))
        try {
            ensureConfig(primary, spare = false)
            fallbackFor(primary)?.let { runCatching { ensureConfig(it.id, spare = true) } }
            up(primary, null)
        } catch (e: Exception) {
            _ui.value = VpnUi(Phase.ERROR, primary, regionName(primary), note = message(e))
            throw e
        }
    }

    suspend fun disconnect() = withContext(Dispatchers.IO) {
        monitor?.cancel()
        runCatching { backend.setState(tunnel, Tunnel.State.DOWN, null) }
        _ui.value = VpnUi(regionId = _ui.value.regionId, regionName = _ui.value.regionName)
    }

    /** A spare is fetched together with the main region so failover works without the server. */
    private fun ensureConfig(region: String, spare: Boolean) {
        if (prefs.contains("config_$region")) return
        val c = cookie ?: throw SignedOut()
        val csrf = api.session(c).csrf
        val name = "Android " + regionName(region) + if (spare) " (cadangan)" else ""
        val config = api.createDevice(c, csrf, region, name)
        prefs.edit().putString("config_$region", config).apply()
    }

    private fun up(region: String, note: String?) {
        val text = prefs.getString("config_$region", null) ?: throw ApiError("no_config")
        val config = Config.parse(text.byteInputStream())
        switching = true
        try {
            if (backend.getState(tunnel) == Tunnel.State.UP) backend.setState(tunnel, Tunnel.State.DOWN, null)
            backend.setState(tunnel, Tunnel.State.UP, config)
        } finally {
            switching = false
        }
        upSince = System.currentTimeMillis()
        probingSince = 0L
        // The node's gateway is .1 of the device's /32 address, e.g. 10.8.2.3 -> 10.8.2.1.
        gateway = config.`interface`.addresses.firstOrNull()?.address?.address?.let {
            InetAddress.getByAddress(byteArrayOf(it[0], it[1], it[2], 1))
        }
        _ui.value = VpnUi(Phase.ON, region, regionName(region), note = note)
        startMonitor()
    }

    private fun startMonitor() {
        monitor?.cancel()
        monitor = scope.launch {
            while (isActive) {
                delay(3000)
                val st = _ui.value
                val stats = runCatching { backend.getStatistics(tunnel) }.getOrNull() ?: continue
                val last = stats.peers().maxOfOrNull { stats.peer(it)?.latestHandshakeEpochMillis() ?: 0L } ?: 0L
                val now = System.currentTimeMillis()
                val ago = if (last > 0) (now - last) / 1000 else null
                _ui.value = st.copy(handshakeAgoSec = ago, rxBytes = stats.totalRx(), txBytes = stats.totalTx())
                // WireGuard renews the handshake only while the phone sends something, so an
                // old handshake can just mean an idle phone. When it gets old (none 15 s after
                // connecting, or older than the 2-minute rekey plus slack), send probes to the
                // node's gateway through the tunnel: they force a new handshake, retried every
                // 5 s. Only 30 s of probing without one means the region is not answering.
                val stale = if (last == 0L) now - upSince > 15_000 else now - last > 135_000
                if (!stale) {
                    probingSince = 0L
                    continue
                }
                if (probingSince == 0L || last > probingSince) probingSince = now
                probe()
                if (now - probingSince < 30_000) continue
                val region = st.regionId ?: continue
                val fallback = fallbackFor(region)
                if (fallback != null && prefs.contains("config_${fallback.id}") && region == selectedRegion) {
                    runCatching {
                        up(fallback.id, "${st.regionName} tidak merespons, dialihkan ke ${fallback.name}")
                    }.onFailure { _ui.value = st.copy(phase = Phase.ERROR, note = message(it)) }
                } else if (st.phase != Phase.ERROR) {
                    _ui.value = _ui.value.copy(phase = Phase.ERROR, note = "Server ${st.regionName} tidak merespons")
                }
            }
        }
    }

    /** One small UDP packet into the tunnel (discard port); its only job is to make WireGuard handshake. */
    private fun probe() {
        val target = gateway ?: return
        runCatching {
            DatagramSocket().use { it.send(DatagramPacket(byteArrayOf(0), 1, target, 9)) }
        }
    }

    fun message(e: Throwable): String = when (e) {
        is SignedOut -> "Sesi berakhir. Masuk lagi untuk membuat konfigurasi."
        is ApiError -> when (e.code) {
            "credentials" -> "Email atau kata sandi salah."
            "rate_limited" -> "Terlalu banyak percobaan. Tunggu 15 menit."
            "region_closed" -> "Wilayah ini sedang tidak menerima perangkat baru."
            "region_full" -> "Wilayah ini penuh."
            else -> "Gagal: ${e.code}"
        }
        is java.io.IOException -> "Tidak dapat menghubungi server."
        else -> "Gagal menyalakan VPN."
    }
}
