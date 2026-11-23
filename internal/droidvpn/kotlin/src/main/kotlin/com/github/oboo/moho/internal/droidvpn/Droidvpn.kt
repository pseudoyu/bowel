package com.github.oboo.moho.internal.droidvpn

import android.app.Activity
import android.content.Intent
import android.net.VpnService
import dev.mygo.Native
import dev.mygo.NativeCloser
import dev.mygo.PluginHost
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.util.concurrent.CopyOnWriteArrayList

// The implementation of package droidvpn on Android: Go asks for the VPN,
// BowelVpnService runs it, and VpnState carries how it goes back to Go.

fun makeVPN(): VPN = AndroidVPN()

private class AndroidVPN : VPN {
    override suspend fun prepare(): Boolean {
        val ask = VpnService.prepare(Native.context) ?: return true
        val answer = CompletableDeferred<Boolean>()
        withContext(Dispatchers.Main) {
            PluginHost.startForResult(ask) { code, _ -> answer.complete(code == Activity.RESULT_OK) }
        }
        return answer.await()
    }

    override fun start(dir: String, ctl: String, env: List<String>) {
        val ctx = Native.context
        val intent = Intent(ctx, BowelVpnService::class.java)
            .setAction(BowelVpnService.ACTION_START)
            .putExtra(BowelVpnService.EXTRA_DIR, dir)
            .putExtra(BowelVpnService.EXTRA_CTL, ctl)
            .putExtra(BowelVpnService.EXTRA_ENV, env.toTypedArray())
        VpnState.set(State("connecting", 0, ""))
        ctx.startForegroundService(intent)
    }

    override fun stop() {
        val ctx = Native.context
        ctx.startService(Intent(ctx, BowelVpnService::class.java).setAction(BowelVpnService.ACTION_STOP))
    }

    override fun state(): State = VpnState.now

    override fun onState(f: (State) -> Unit): AutoCloseable {
        VpnState.listeners.add(f)
        return NativeCloser { VpnState.listeners.remove(f) }
    }

    override fun nativeLibraryDir(): String = Native.context.applicationInfo.nativeLibraryDir
}

/** The VPN's state, for the whole process: the service outlives the activity. */
internal object VpnState {
    @Volatile
    var now = State("off", 0, "")
        private set

    val listeners = CopyOnWriteArrayList<(State) -> Unit>()

    fun set(s: State) {
        now = s
        for (f in listeners) f(s)
    }
}
