package net.sismul.app

import android.app.Activity
import android.content.res.ColorStateList
import android.net.VpnService
import android.os.Bundle
import android.view.View
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.core.content.ContextCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import com.google.android.material.chip.Chip
import com.google.android.material.color.MaterialColors
import com.google.android.material.dialog.MaterialAlertDialogBuilder
import kotlinx.coroutines.launch
import net.sismul.app.databinding.ActivityMainBinding

class MainActivity : AppCompatActivity() {
    private lateinit var b: ActivityMainBinding
    private val vpn get() = (application as SismulApp).vpn

    private val askVpn = registerForActivityResult(ActivityResultContracts.StartActivityForResult()) {
        if (it.resultCode == Activity.RESULT_OK) startTunnel()
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        b = ActivityMainBinding.inflate(layoutInflater)
        setContentView(b.root)

        b.signIn.setOnClickListener { signIn() }
        b.signOut.setOnClickListener {
            confirm("Keluar dari akun?", "Konfigurasi VPN di ponsel ini akan dihapus. Perangkatnya tetap ada di dasbor web sampai dicabut.") {
                lifecycleScope.launch { vpn.signOut(); showLogin() }
            }
        }
        b.reset.setOnClickListener {
            confirm("Buat ulang konfigurasi?", "Gunakan ini jika perangkat dicabut di web. Saat menghubungkan berikutnya, perangkat baru dibuat.") {
                lifecycleScope.launch { vpn.resetDevices() }
            }
        }
        b.power.setOnClickListener { toggle() }

        lifecycleScope.launch {
            repeatOnLifecycle(Lifecycle.State.STARTED) { vpn.ui.collect { render(it) } }
        }
        if (vpn.email == null) showLogin() else showMain()
    }

    private fun signIn() {
        val email = b.email.text.toString().trim()
        val password = b.password.text.toString()
        if (email.isEmpty() || password.isEmpty()) return
        b.signIn.isEnabled = false
        b.loginError.visibility = View.GONE
        lifecycleScope.launch {
            try {
                vpn.signIn(email, password)
                b.password.setText("")
                showMain()
            } catch (e: Exception) {
                b.loginError.text = vpn.message(e)
                b.loginError.visibility = View.VISIBLE
            } finally {
                b.signIn.isEnabled = true
            }
        }
    }

    private fun showLogin() {
        b.mainView.visibility = View.GONE
        b.loginView.visibility = View.VISIBLE
        vpn.email?.let { b.email.setText(it) }
    }

    private fun showMain() {
        b.loginView.visibility = View.GONE
        b.mainView.visibility = View.VISIBLE
        b.account.text = vpn.email
        renderRegions()
        lifecycleScope.launch {
            runCatching { vpn.refreshRegions() }.onSuccess { renderRegions() }
        }
    }

    private fun renderRegions() {
        val regions = vpn.regions()
        b.regions.removeAllViews()
        if (vpn.selectedRegion !in regions.map { it.id }) {
            vpn.selectedRegion = (regions.firstOrNull { it.id == "tyo-1" } ?: regions.firstOrNull())?.id
        }
        for (r in regions) {
            val chip = Chip(this).apply {
                id = View.generateViewId()
                text = r.name
                isCheckable = true
                isChecked = r.id == vpn.selectedRegion
                isEnabled = r.accepting || isChecked
                setOnClickListener { pick(r.id) }
            }
            b.regions.addView(chip)
        }
        val fb = vpn.selectedRegion?.let { vpn.fallbackFor(it) }
        b.fallback.text = if (fb != null) "Jika server tidak merespons, otomatis pindah ke ${fb.name}. Perangkat cadangan \"Android ${fb.name} (cadangan)\" dibuat otomatis saat pertama terhubung." else ""
    }

    private fun pick(region: String) {
        if (region == vpn.selectedRegion) return
        vpn.selectedRegion = region
        renderRegions()
        if (vpn.ui.value.phase == Phase.ON || vpn.ui.value.phase == Phase.ERROR) startTunnel()
    }

    private fun toggle() {
        when (vpn.ui.value.phase) {
            Phase.OFF -> {
                val ask = VpnService.prepare(this)
                if (ask != null) askVpn.launch(ask) else startTunnel()
            }
            Phase.CONNECTING -> Unit
            else -> lifecycleScope.launch { vpn.disconnect() }
        }
    }

    private fun startTunnel() {
        val region = vpn.selectedRegion ?: return
        lifecycleScope.launch {
            try {
                vpn.connect(region)
            } catch (e: SignedOut) {
                showLogin()
                b.loginError.text = vpn.message(e)
                b.loginError.visibility = View.VISIBLE
            } catch (_: Exception) {
                // shown through the state's note
            }
        }
    }

    private fun render(s: VpnUi) {
        val on = s.phase == Phase.ON
        val surface = MaterialColors.getColor(b.root, com.google.android.material.R.attr.colorSurfaceContainerHigh)
        val onSurface = MaterialColors.getColor(b.root, com.google.android.material.R.attr.colorOnSurface)
        val fill = when (s.phase) {
            Phase.ON -> ContextCompat.getColor(this, R.color.connected)
            Phase.ERROR -> ContextCompat.getColor(this, R.color.warning)
            else -> surface
        }
        val ink = if (s.phase == Phase.ON || s.phase == Phase.ERROR) 0xFFFFFFFF.toInt() else onSurface
        b.power.setCardBackgroundColor(fill)
        b.powerIcon.imageTintList = ColorStateList.valueOf(ink)
        b.powerLabel.setTextColor(ink)
        b.powerLabel.text = when (s.phase) {
            Phase.OFF -> "Hubungkan"
            Phase.CONNECTING -> "Menghubungkan"
            Phase.ON -> "Terhubung"
            Phase.ERROR -> "Putuskan"
        }
        b.progress.visibility = if (s.phase == Phase.CONNECTING) View.VISIBLE else View.INVISIBLE
        b.statusTitle.text = when (s.phase) {
            Phase.OFF -> "Tidak terhubung"
            Phase.CONNECTING -> "Menghubungkan ke ${s.regionName}…"
            Phase.ON -> "Terhubung ke ${s.regionName}"
            Phase.ERROR -> "Bermasalah"
        }
        b.statusDetail.text = when {
            on && s.handshakeAgoSec == null -> "Menunggu jabat tangan dengan server…"
            on -> "Jabat tangan ${s.handshakeAgoSec} dtk lalu · ↓ ${size(s.rxBytes)} · ↑ ${size(s.txBytes)}"
            s.phase == Phase.OFF -> "Ketuk tombol untuk menyalakan VPN"
            else -> ""
        }
        b.note.text = s.note
        b.note.visibility = if (s.note.isNullOrEmpty()) View.GONE else View.VISIBLE
        if (s.regionId != null && s.regionId != vpn.selectedRegion && on) {
            // After failover, show which region carries the traffic.
            b.statusTitle.text = "Terhubung ke ${s.regionName} (cadangan)"
        }
    }

    private fun size(n: Long): String = when {
        n >= 1 shl 20 -> "%.1f MB".format(n / 1048576.0)
        n >= 1 shl 10 -> "%.0f KB".format(n / 1024.0)
        else -> "$n B"
    }

    private fun confirm(title: String, text: String, action: () -> Unit) {
        MaterialAlertDialogBuilder(this).setTitle(title).setMessage(text)
            .setNegativeButton("Batal", null)
            .setPositiveButton("Ya") { _, _ -> action() }
            .show()
    }
}
