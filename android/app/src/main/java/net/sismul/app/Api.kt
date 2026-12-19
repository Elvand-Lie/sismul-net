package net.sismul.app

import org.json.JSONObject
import java.io.IOException
import java.net.HttpURLConnection
import java.net.URL
import java.net.URLEncoder

data class Region(val id: String, val name: String, val state: String, val accepting: Boolean)
data class Session(val email: String, val csrf: String, val regions: List<Region>)
class SignedOut : IOException("signed out")
class ApiError(val code: String) : IOException(code)

/** Talks to the SismulNet control plane: the normal login form, then two JSON endpoints. */
class Api(private val server: String) {

    /** Returns the session cookie, or throws ApiError("credentials"/"rate_limited"). */
    fun login(email: String, password: String): String {
        val body = "email=" + enc(email) + "&password=" + enc(password)
        val c = open("/login", "POST", null)
        c.setRequestProperty("Content-Type", "application/x-www-form-urlencoded")
        c.outputStream.use { it.write(body.toByteArray()) }
        val code = c.responseCode
        val cookie = c.headerFields.entries
            .filter { it.key.equals("Set-Cookie", ignoreCase = true) }
            .flatMap { it.value }
            .firstOrNull { it.startsWith("sismulnet_session=") }
            ?.substringBefore(';')?.substringAfter('=')
        c.disconnect()
        return when {
            code == 303 && !cookie.isNullOrEmpty() -> cookie
            code == 429 -> throw ApiError("rate_limited")
            code == 401 -> throw ApiError("credentials")
            else -> throw ApiError("http_$code")
        }
    }

    fun session(cookie: String): Session {
        val json = JSONObject(read(open("/api/app/session", "GET", cookie)))
        val list = json.getJSONArray("regions")
        val regions = (0 until list.length()).map {
            val r = list.getJSONObject(it)
            Region(r.getString("id"), r.getString("name"), r.getString("state"), r.getBoolean("accepting"))
        }
        return Session(json.getString("email"), json.getString("csrf"), regions)
    }

    /** Creates a phone device in [region] and returns its one-time WireGuard config. */
    fun createDevice(cookie: String, csrf: String, region: String, name: String): String {
        val c = open("/api/app/devices", "POST", cookie)
        c.setRequestProperty("Content-Type", "application/json")
        c.setRequestProperty("X-CSRF-Token", csrf)
        c.outputStream.use { it.write(JSONObject(mapOf("region" to region, "name" to name)).toString().toByteArray()) }
        return JSONObject(read(c)).getString("config")
    }

    private fun open(path: String, method: String, cookie: String?): HttpURLConnection {
        val c = URL(server + path).openConnection() as HttpURLConnection
        c.requestMethod = method
        c.instanceFollowRedirects = false
        c.connectTimeout = 15000
        c.readTimeout = 20000
        c.setRequestProperty("Accept", "application/json")
        if (cookie != null) c.setRequestProperty("Cookie", "sismulnet_session=$cookie")
        if (method == "POST") c.doOutput = true
        return c
    }

    private fun read(c: HttpURLConnection): String {
        try {
            val code = c.responseCode
            if (code == 401 || code == 303) throw SignedOut()
            if (code !in 200..299) {
                val err = c.errorStream?.bufferedReader()?.readText().orEmpty()
                throw ApiError(runCatching { JSONObject(err).getString("error") }.getOrDefault("http_$code"))
            }
            return c.inputStream.bufferedReader().readText()
        } finally {
            c.disconnect()
        }
    }

    private fun enc(s: String) = URLEncoder.encode(s, "UTF-8")
}
