package net.sismul.app

import android.app.Application

class SismulApp : Application() {
    lateinit var vpn: VpnController
        private set

    override fun onCreate() {
        super.onCreate()
        vpn = VpnController(this)
    }
}
