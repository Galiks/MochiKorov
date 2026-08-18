package com.mochikorov.host

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Intent
import android.os.Build
import android.os.IBinder
import androidx.core.app.NotificationCompat
import mochikorov.Mochikorov

class MochiKorovService : Service() {

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (intent?.action == ACTION_STOP) {
            stopSelf()
            return START_NOT_STICKY
        }

        startForeground(NOTIF_ID, buildNotification())

        val dataDir = "$filesDir/data"
        val err = Mochikorov.StartServer(":8080", dataDir)
        if (err.isNotEmpty()) {
            // server failed to start: notify via channel and stop
            stopSelf()
            return START_NOT_STICKY
        }

        return START_STICKY
    }

    private fun buildNotification(): Notification {
        ensureChannel()

        val stopIntent = Intent(this, MochiKorovService::class.java).setAction(ACTION_STOP)
        val stopPending = PendingIntent.getService(
            this, 0, stopIntent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )

        val openIntent = Intent(this, MainActivity::class.java)
        val openPending = PendingIntent.getActivity(
            this, 1, openIntent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )

        return NotificationCompat.Builder(this, CHANNEL_ID)
            .setSmallIcon(android.R.drawable.ic_menu_compass)
            .setContentTitle("MochiKorov Host")
            .setContentText("Сервер запущен. Играйте с другого устройства в той же WiFi-сети.")
            .setContentIntent(openPending)
            .setOngoing(true)
            .addAction(android.R.drawable.ic_menu_close_clear_cancel, "Остановить", stopPending)
            .build()
    }

    private fun ensureChannel() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val manager = getSystemService(NotificationManager::class.java)
            val channel = NotificationChannel(
                CHANNEL_ID,
                "MochiKorov server",
                NotificationManager.IMPORTANCE_LOW
            )
            channel.description = "MochiKorov LAN server status"
            manager.createNotificationChannel(channel)
        }
    }

    override fun onDestroy() {
        Mochikorov.StopServer()
        super.onDestroy()
    }

    companion object {
        private const val CHANNEL_ID = "mochikorov"
        private const val NOTIF_ID = 1001
        private const val ACTION_STOP = "com.mochikorov.host.STOP"
    }
}