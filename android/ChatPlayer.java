/*
 * Serializes offline message synthesis and streams mono float PCM to Android.
 * A replacement invalidates older work, including outstanding model loads.
 */
package org.ebe.host;

import android.content.res.AssetManager;
import android.media.*;
import android.os.SystemClock;
import android.util.Log;
import android.widget.Toast;
import java.util.concurrent.*;

final class ChatPlayer {
    private final MainActivity host;
    private final ExecutorService worker = Executors.newSingleThreadExecutor();
    private volatile Request current;
    private PocketModel model;

    ChatPlayer(MainActivity activity) {
        host = activity;
    }
    boolean playing() {
        return current != null;
    }
    synchronized void play(String text) {
        Request old = current;
        current = null;
        if (old != null) old.silence();
        if (!text.isEmpty() && !worker.isShutdown()) {
            current = new Request(text);
            worker.execute(current);
        }
    }
    synchronized void close() {
        play("");
        worker.execute(new Runnable() {
            public void run() {
                if (model != null) model.close();
            }
        });
        worker.shutdown();
    }
    private final class Request implements Runnable, PocketModel.Sink {
        private final String message;
        private final long start = SystemClock.elapsedRealtime();
        private AudioTrack track;
        private int written;
        private boolean started;

        private void begin(){
            if(started || written==0 || !active())return;
            track.play();
            started=true;
            Log.i("MycoSpeech","event=first_pcm elapsed_ms="+(SystemClock.elapsedRealtime()-start));
        }
        Request(String text) {
            message = text;
        }
        public boolean active() {
            return current == this;
        }
        synchronized void silence() {
            if (track != null && track.getState() == AudioTrack.STATE_INITIALIZED) {
                track.pause();
                track.flush();
            }
        }
        public void write(float[] pcm) throws Exception {
            int offset = 0;
            while (offset < pcm.length && active()) {
                int count;
                synchronized (this) {
                    if (!active()) return;
                    count = track.write(pcm, offset, pcm.length - offset, AudioTrack.WRITE_NON_BLOCKING);
                    if (count < 0) throw new IllegalStateException();
                    written += count;
                    // Queue six frames before playback to absorb decoder jitter.
                    if(written>=11520 || count==0)begin();
                }
                offset += count;
                if (count == 0) Thread.sleep(5);
            }
        }
        public void run() {
            if (!active()) return;
            try {
                if (model == null) model = new PocketModel(host.getAssets());
                if (!active()) return;
                int min = AudioTrack.getMinBufferSize(24000, AudioFormat.CHANNEL_OUT_MONO, AudioFormat.ENCODING_PCM_FLOAT);
                track = new AudioTrack(AudioManager.STREAM_MUSIC, 24000, AudioFormat.CHANNEL_OUT_MONO,
                    AudioFormat.ENCODING_PCM_FLOAT, Math.max(min, 65536), AudioTrack.MODE_STREAM);
                model.speak(message, this);
                synchronized(this){begin();}
                while (active() && track.getPlaybackHeadPosition() < written) Thread.sleep(10);
                if (active()) Log.i("MycoSpeech", "component=chat event=finished elapsed_ms=" +
                    (SystemClock.elapsedRealtime() - start) + " audio_ms=" + written/24 +
                    " underruns=" + (android.os.Build.VERSION.SDK_INT >= 24 ? track.getUnderrunCount() : -1));
            } catch (Exception | LinkageError failure) {
                if (active()) {
                    StackTraceElement[] frames = failure.getStackTrace();
                    Log.e("MycoSpeech", "component=chat event=failed error=" + failure.getClass().getSimpleName()
                        + " at=" + (frames.length == 0 ? "unknown" : frames[0]));
                    host.runOnUiThread(new Runnable() {
                        public void run() {
                            Toast.makeText(host, "Cannot "+(model==null?"load the offline voice":"play generated speech")+" ("+failure.getClass().getSimpleName()+").", Toast.LENGTH_LONG).show();
                        }
                    });
                }
            } finally {
                synchronized (ChatPlayer.this) {
                    if (active()) current = null;
                    if (track != null) track.release();
                }
            }
        }
    }
}
