package com.oboo.bowel

import android.app.PendingIntent
import android.content.Intent
import android.net.VpnService
import android.os.Build
import android.service.quicksettings.Tile
import android.service.quicksettings.TileService
import com.github.oboo.moho.internal.droidvpn.BowelVpnService
import com.github.oboo.moho.internal.droidvpn.State
import com.github.oboo.moho.internal.droidvpn.VpnState

/**
 * The Quick Settings tile, as the Flutter app's: lit while the VPN is up or
 * coming up, and a tap turns it on or off. It asks as the notification's
 * button does (BowelVpnService), so that the app's own switch follows.
 *
 * Its name is the Flutter app's tile's: the system keeps a tile by its
 * component, so the one a user added stays through the update to this app.
 */
class BowelTileService : TileService() {
    private val onState: (State) -> Unit = { refresh() }

    override fun onStartListening() {
        VpnState.listeners.add(onState)
        refresh()
    }

    override fun onStopListening() {
        VpnState.listeners.remove(onState)
    }

    override fun onClick() {
        if (isLocked) unlockAndRun(::toggle) else toggle()
    }

    private fun toggle() {
        val service = Intent(this, BowelVpnService::class.java)
        when {
            VpnState.active -> startService(service.setAction(BowelVpnService.ACTION_DISCONNECT))
            // The consent dialog needs an activity, and the app has the switch.
            VpnService.prepare(this) != null -> openApp()
            else -> startForegroundService(service.setAction(BowelVpnService.ACTION_CONNECT))
        }
    }

    private fun openApp() {
        val app = packageManager.getLaunchIntentForPackage(packageName) ?: return
        app.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
            startActivityAndCollapse(PendingIntent.getActivity(this, 0, app, PendingIntent.FLAG_IMMUTABLE))
        } else {
            @Suppress("DEPRECATION")
            startActivityAndCollapse(app)
        }
    }

    private fun refresh() {
        val tile = qsTile ?: return
        tile.state = if (VpnState.active) Tile.STATE_ACTIVE else Tile.STATE_INACTIVE
        tile.updateTile()
    }
}
