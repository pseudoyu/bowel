package com.github.oboo.moho.internal.droidvpn

import android.Manifest
import android.app.Activity
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.VpnService
import android.os.Build
import android.provider.Settings
import dev.mygo.Native
import dev.mygo.NativeCloser
import dev.mygo.PluginHost
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.text.Collator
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

    override fun onAsk(f: (Boolean) -> Unit): AutoCloseable {
        VpnAsk.listen(f)
        return NativeCloser { VpnAsk.listeners.remove(f) }
    }

    override suspend fun askNotifications(): Boolean {
        val ctx = Native.context
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return true
        if (ctx.checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED) return true
        val answer = CompletableDeferred<Boolean>()
        withContext(Dispatchers.Main) {
            PluginHost.requestPermissions(arrayOf(Manifest.permission.POST_NOTIFICATIONS)) { answer.complete(it) }
        }
        return answer.await()
    }

    override fun setSpeed(s: Speed) {
        VpnSpeed.listener?.invoke(s)
    }

    override fun setExcluded(apps: List<String>) {
        prefs(Native.context).edit().putString(PREF_EXCLUDED, apps.joinToString(",")).apply()
    }

    override fun apps(): List<AppInfo> {
        val pm = Native.context.packageManager
        val own = Native.context.packageName
        val launch = Intent(Intent.ACTION_MAIN).addCategory(Intent.CATEGORY_LAUNCHER)
        val collator = Collator.getInstance()
        return pm.queryIntentActivities(launch, 0)
            .map { it.activityInfo }
            .filter { it.packageName != own }
            .distinctBy { it.packageName }
            .map { AppInfo(it.packageName, it.loadLabel(pm).toString()) }
            .sortedWith { a, b -> collator.compare(a.name, b.name) }
    }

    override fun canSeeApp(id: String): Boolean = try {
        Native.context.packageManager.getPackageInfo(id, 0)
        true
    } catch (_: PackageManager.NameNotFoundException) {
        false
    }

    override fun openVPNSettings() {
        val ctx = Native.activity ?: Native.context
        ctx.startActivity(Intent(Settings.ACTION_VPN_SETTINGS).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
    }
}

internal const val PREFS = "bowel"
internal const val PREF_EXCLUDED = "vpnExcluded"

internal fun prefs(c: Context) = c.getSharedPreferences(PREFS, Context.MODE_PRIVATE)

/** The VPN's state, for the whole process: the service outlives the activity. */
internal object VpnState {
    @Volatile
    var now = State("off", 0, "")
        private set

    /** Up, or coming up: what the tile lights for. */
    val active: Boolean get() = now.status == "on" || now.status == "connecting"

    val listeners = CopyOnWriteArrayList<(State) -> Unit>()

    fun set(s: State) {
        now = s
        for (f in listeners) f(s)
    }
}

/**
 * What asks for the VPN outside the app's window: the tile, the system and
 * the notification's button. Go, which keeps whether the VPN is wanted and
 * writes the core's config, hears it and starts or stops the VPN as its own
 * switch does. What was asked before Go listened waits for it.
 */
internal object VpnAsk {
    val listeners = CopyOnWriteArrayList<(Boolean) -> Unit>()

    @Volatile
    private var pending: Boolean? = null

    /** Tells Go, and reports whether anyone heard: not yet, when Go has still to start. */
    fun ask(on: Boolean): Boolean {
        if (listeners.isEmpty()) {
            pending = on
            return false
        }
        for (f in listeners) f(on)
        return true
    }

    fun listen(f: (Boolean) -> Unit) {
        listeners.add(f)
        val p = pending ?: return
        pending = null
        f(p)
    }
}

/** Where the running service takes the speeds its notification shows. */
internal object VpnSpeed {
    @Volatile
    var listener: ((Speed) -> Unit)? = null

    /** Three significant figures, as the app's own speed readouts. */
    fun text(bytes: Long): String {
        val units = arrayOf("B", "KB", "MB", "GB", "TB")
        var v = bytes.toDouble()
        var i = 0
        while (v >= 1024 && i < units.size - 1) {
            v /= 1024
            i++
        }
        if (i == 0) return "$bytes B/s"
        val n = when {
            v >= 100 -> "%.0f"
            v >= 10 -> "%.1f"
            else -> "%.2f"
        }.format(java.util.Locale.ROOT, v)
        return "$n ${units[i]}/s"
    }
}
