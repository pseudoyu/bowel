package com.github.oboo.moho.internal.droidvpn

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Intent
import android.content.pm.ServiceInfo
import android.graphics.drawable.Icon
import android.net.LocalSocket
import android.net.LocalSocketAddress
import android.net.VpnService
import android.os.Build
import android.os.ParcelFileDescriptor
import android.util.Log
import java.io.File
import java.io.FileWriter
import java.io.IOException
import java.util.concurrent.TimeUnit

/**
 * The VPN, as the Flutter app's (mobile/flutter/.../BowelVpnService.kt) less
 * what the Dart bridge did: mihomo runs as a process of its own, started from
 * the app's native library folder through the launcher, which takes the TUN.
 * The app is left out of its own VPN, so the core, under the same UID,
 * reaches the network directly and never loops back into the TUN.
 */
class BowelVpnService : VpnService() {
    @Volatile
    private var stopping = false

    @Volatile
    private var process: Process? = null
    private var worker: Thread? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (intent?.action == ACTION_STOP) {
            stop()
            return START_NOT_STICKY
        }
        val dir = intent?.getStringExtra(EXTRA_DIR)
        val ctl = intent?.getStringExtra(EXTRA_CTL)
        if (dir == null || ctl == null) {
            // Restarted by the system with no one to say where the core
            // runs: the app starts it again.
            stopSelf()
            return START_NOT_STICKY
        }
        val env: Array<String> = intent.getStringArrayExtra(EXTRA_ENV)?.map { it.toString() }?.toTypedArray() ?: emptyArray()
        showNotification()
        if (worker?.isAlive != true) {
            stopping = false
            // mihomo is told to exit when the thread that started it ends, so
            // this thread lives exactly as long as the core does.
            worker = Thread({ run(File(dir), File(ctl), env) }, "bowel-core").apply { start() }
        }
        return START_NOT_STICKY
    }

    override fun onRevoke() {
        stop()
    }

    override fun onDestroy() {
        stop()
        super.onDestroy()
    }

    private fun stop() {
        stopping = true
        process?.destroy()
        val core = process
        if (core != null) {
            Thread {
                if (!core.waitFor(STOP_TIMEOUT_SECONDS, TimeUnit.SECONDS)) core.destroyForcibly()
            }.start()
        }
        if (worker?.isAlive != true) finish()
    }

    private fun finish() {
        stopForeground(STOP_FOREGROUND_REMOVE)
        stopSelf()
    }

    private fun run(dir: File, ctl: File, env: Array<String>) {
        var failure = ""
        var tun: ParcelFileDescriptor? = null
        try {
            VpnState.set(State("connecting", 0, ""))
            tun = openTun()
            val core = startCore(dir, ctl, env)
            process = core
            // Without its TUN the core would run on while the phone's traffic
            // goes nowhere: end it, so the failure shows.
            val log = CoreLog(File(dir, "core.log")) { core.destroy() }
            Thread({ log.readAll(core) }, "bowel-core-log").start()
            sendDescriptor(File(dir, "tunfd.sock"), tun, core)
            waitForController(ctl, core)
            // Rules for apps: only from Android 10 does Android say which app
            // owns a connection.
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                ConnectionOwners(this, File(dir, ConnectionOwners.SOCKET)) { !stopping && core.isAlive }.start()
            }
            if (!stopping) VpnState.set(State("on", pid(core).toLong(), ""))
            val code = core.waitFor()
            if (!stopping) failure = log.fatal ?: log.lastLines().ifEmpty { "core exited with $code" }
        } catch (e: Exception) {
            Log.e(TAG, "vpn failed", e)
            failure = e.message ?: e.toString()
            process?.destroyForcibly()
        } finally {
            tun?.close()
            process = null
            VpnState.set(if (failure.isEmpty()) State("off", 0, "") else State("error", 0, failure))
            finish()
        }
    }

    private fun openTun(): ParcelFileDescriptor {
        val builder = Builder()
            .setSession("bowel")
            .setMtu(1500)
            .addAddress("198.18.0.1", 30)
            .addRoute("0.0.0.0", 0)
            // Anything inside the TUN: mihomo answers all of port 53 itself.
            .addDnsServer("198.18.0.2")
            .addDisallowedApplication(packageName)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) builder.setMetered(false)
        return builder.establish() ?: throw IOException("the VPN permission was taken back")
    }

    private fun startCore(dir: File, ctl: File, env: Array<String>): Process {
        val libs = applicationInfo.nativeLibraryDir
        val b = ProcessBuilder("$libs/liblauncher.so", dir.path, "$libs/libmihomo.so", ctl.path)
            .directory(dir)
            .redirectErrorStream(true)
        for (kv in env) {
            val i = kv.indexOf('=')
            if (i > 0) b.environment()[kv.substring(0, i)] = kv.substring(i + 1)
        }
        return b.start()
    }

    // The launcher listens once on a socket in the core's folder.
    private fun sendDescriptor(path: File, tun: ParcelFileDescriptor, core: Process) {
        val deadline = System.currentTimeMillis() + DESCRIPTOR_TIMEOUT_MS
        while (true) {
            val socket = LocalSocket()
            try {
                socket.connect(LocalSocketAddress(path.path, LocalSocketAddress.Namespace.FILESYSTEM))
                socket.setFileDescriptorsForSend(arrayOf(tun.fileDescriptor))
                socket.outputStream.write(1)
                socket.outputStream.flush()
                // The launcher closes first, once it holds the descriptor.
                socket.inputStream.read()
                return
            } catch (e: IOException) {
                if (!core.isAlive || System.currentTimeMillis() > deadline) throw e
                Thread.sleep(POLL_MS)
            } finally {
                socket.close()
            }
        }
    }

    private fun waitForController(path: File, core: Process) {
        val deadline = System.currentTimeMillis() + CONTROLLER_TIMEOUT_MS
        while (!stopping) {
            if (!core.isAlive) return
            val socket = LocalSocket()
            try {
                socket.connect(LocalSocketAddress(path.path, LocalSocketAddress.Namespace.FILESYSTEM))
                return
            } catch (e: IOException) {
                if (System.currentTimeMillis() > deadline) throw IOException("the core does not answer", e)
                Thread.sleep(POLL_MS)
            } finally {
                socket.close()
            }
        }
    }

    private fun showNotification() {
        val manager = getSystemService(NotificationManager::class.java)
        manager.createNotificationChannel(NotificationChannel(CHANNEL, "VPN", NotificationManager.IMPORTANCE_LOW))
        val launch = packageManager.getLaunchIntentForPackage(packageName)
        val open = PendingIntent.getActivity(this, 0, launch, PendingIntent.FLAG_IMMUTABLE)
        val disconnect = PendingIntent.getService(
            this, 0, Intent(this, BowelVpnService::class.java).setAction(ACTION_STOP), PendingIntent.FLAG_IMMUTABLE,
        )
        val n = Notification.Builder(this, CHANNEL)
            .setSmallIcon(R.drawable.ic_stat_bowel)
            .setContentTitle("bowel")
            .setContentText("接管中")
            .setContentIntent(open)
            .setOngoing(true)
            .setOnlyAlertOnce(true)
            .setShowWhen(false)
            .addAction(Notification.Action.Builder(Icon.createWithResource(this, R.drawable.ic_stat_bowel), "断开", disconnect).build())
            .build()
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
            startForeground(NOTIFICATION_ID, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE)
        } else {
            startForeground(NOTIFICATION_ID, n)
        }
    }

    /** Keeps the core's output for logcat, a file, and the error shown when it dies. */
    private class CoreLog(file: File, private val onFatal: () -> Unit) {
        private val writer = FileWriter(file, false)
        private val last = ArrayDeque<String>()

        @Volatile
        var fatal: String? = null
            private set

        fun readAll(core: Process) {
            try {
                core.inputStream.bufferedReader().forEachLine(::add)
            } catch (_: IOException) {
                // Process.destroy closes the stream under this read.
            } finally {
                synchronized(this) { writer.close() }
            }
        }

        @Synchronized
        private fun add(line: String) {
            Log.i(TAG, line)
            writer.appendLine(line)
            writer.flush()
            last.addLast(line)
            if (last.size > ERROR_LINES) last.removeFirst()
            if (fatal == null && TUN_FAILED in line) {
                fatal = line
                onFatal()
            }
        }

        @Synchronized
        fun lastLines() = last.joinToString("\n")
    }

    companion object {
        const val ACTION_START = "com.github.oboo.moho.vpn.START"
        const val ACTION_STOP = "com.github.oboo.moho.vpn.STOP"
        const val EXTRA_DIR = "dir"
        const val EXTRA_CTL = "ctl"
        const val EXTRA_ENV = "env"

        private const val TAG = "bowel-core"
        private const val CHANNEL = "vpn"
        private const val NOTIFICATION_ID = 1
        private const val ERROR_LINES = 5
        private const val TUN_FAILED = "Start TUN listening error"
        private const val POLL_MS = 100L
        private const val DESCRIPTOR_TIMEOUT_MS = 10_000L
        private const val CONTROLLER_TIMEOUT_MS = 30_000L
        private const val STOP_TIMEOUT_SECONDS = 3L

        // Android's Process has no pid() before API 33's ProcessHandle, but
        // names it: "Process[pid=1234, hasExited=false]".
        fun pid(p: Process): Int = Regex("pid=(\\d+)").find(p.toString())?.groupValues?.get(1)?.toIntOrNull() ?: 0
    }
}
