package org.ebe.host;

import android.app.AlertDialog;
import android.content.Intent;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.os.Build;
import android.provider.Settings;
import android.util.Log;
import org.ebe.mobilegame.Mobilegame;
import java.io.*;
import java.net.URL;
import java.security.MessageDigest;
import java.util.Arrays;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import javax.net.ssl.HttpsURLConnection;

// Only enabled by the development packager. No API credentials or local identifiers.
final class DevUpdates {
    static final String CHANNEL = "https://raw.githubusercontent.com/cjtrowbridge/myco-app/main/releases/android/arm64/app/latest.apk";
    private final MainActivity activity;
    private final ExecutorService worker = Executors.newSingleThreadExecutor();
    private final int installed;
    private boolean checking, closed, visible;
    private int offer;
    private String responseTag;
    private AlertDialog prompt;

    DevUpdates(MainActivity activity) {
        this.activity = activity;
        try {
            PackageInfo info = activity.getPackageManager().getPackageInfo(
                activity.getPackageName(), PackageManager.GET_META_DATA);
            installed = info.versionCode;
        } catch (PackageManager.NameNotFoundException e) { throw new IllegalStateException(e); }
    }

    void check(String reason) {
        if (closed || prompt != null) return;
        Log.i("MycoUpdate", reason + (checking ? " joined active check" : " checking"));
        if (checking) return;
        checking = true;
        offer = 0;
        status("Checking GitHub…");
        worker.execute(() -> {
            File partial = null;
            try {
                partial = File.createTempFile("myco-", ".part", activity.getCacheDir());
                android.content.SharedPreferences prefs=activity.getSharedPreferences("updates",0);
                String tag=prefs.getInt("installed",0)==installed?prefs.getString("etag",null):null;
                byte[] digest = download(partial,tag);
                if(digest==null){finish(0,"No newer build");return;}
                MessageDigest local = MessageDigest.getInstance("SHA-256");
                try (InputStream in = new FileInputStream(activity.getApplicationInfo().sourceDir)) {
                    byte[] buffer = new byte[16384];
                    for (int n; (n = in.read(buffer)) != -1;) local.update(buffer, 0, n);
                }
                if (Arrays.equals(digest, local.digest())) {
                    prefs.edit().putInt("installed",installed).putString("etag",responseTag).apply();
                    finish(0, "No newer build");
                    return;
                }
                int version = verify(partial);
                if (!partial.renameTo(new File(activity.getCacheDir(), "update.apk"))) throw new IOException();
                finish(version, "Build " + version + " available");
            } catch (Exception e) {
                finish(0, "Check unavailable · retry later");
            } finally {
                if (partial != null) partial.delete();
            }
        });
    }

    private void status(String value) {
        Mobilegame.action("update-status",installed+" · "+value);
    }

    private void finish(int next, String message) {
        activity.runOnUiThread(() -> {
            if (closed) return;
            checking = false;
            offer = next;
            Log.i("MycoUpdate",message);
            status(message);
            maybePrompt();
        });
    }

    void resume() { visible = true; maybePrompt(); }
    void pause() { visible = false; }
    void close() {
        closed = true;
        if (prompt != null) prompt.dismiss();
        worker.shutdownNow();
    }

    private void maybePrompt() {
        if (offer == 0 || !visible || closed || prompt != null) return;
        int version = offer;
        offer = 0;
        prompt = new AlertDialog.Builder(activity).setTitle("Myco update available")
            .setMessage("Install build " + version + " from GitHub? Android will ask before installing.")
            .setNegativeButton("Later", null)
            .setPositiveButton("Install", (d,w) -> install())
            .setOnDismissListener(d -> prompt = null).show();
    }

    private void install() {
        if (closed) return;
        try {
            if (Build.VERSION.SDK_INT >= 26 && !activity.getPackageManager().canRequestPackageInstalls()) {
                status("Allow installs, then check again");
                activity.startActivity(new Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,
                    Uri.parse("package:" + activity.getPackageName())));
                return;
            }
            Intent intent = new Intent(Intent.ACTION_VIEW)
                .setDataAndType(Uri.parse("content://" + activity.getPackageName() + ".updates/update.apk"), UpdateFile.TYPE)
                .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
            activity.startActivity(intent);
            status("Installer opened");
        } catch (RuntimeException e) { status("Installer unavailable"); }
    }

    private int verify(File file) throws Exception {
        PackageManager pm = activity.getPackageManager();
        PackageInfo mine = pm.getPackageInfo(activity.getPackageName(), PackageManager.GET_SIGNATURES);
        PackageInfo apk = pm.getPackageArchiveInfo(file.getPath(), PackageManager.GET_SIGNATURES);
        if (apk == null || !mine.packageName.equals(apk.packageName) || apk.versionCode <= installed ||
            mine.signatures == null || mine.signatures.length != 1 ||
            !Arrays.equals(mine.signatures, apk.signatures)) throw new IOException();
        return apk.versionCode;
    }

    private byte[] download(File file,String tag) throws Exception {
        int limit = 100 * 1024 * 1024;
        long deadline = android.os.SystemClock.elapsedRealtime() + 900000;
        HttpsURLConnection con = (HttpsURLConnection) new URL(CHANNEL).openConnection();
        try {
            con.setConnectTimeout(8000);
            con.setReadTimeout(10000);
            con.setInstanceFollowRedirects(false);
            con.setUseCaches(false);
            con.setRequestProperty("Accept-Encoding", "identity");
            if(tag!=null)con.setRequestProperty("If-None-Match",tag);
            int code=con.getResponseCode();
            if(code==304 && tag!=null)return null;
            if(code!=200)throw new IOException();
            responseTag=con.getHeaderField("ETag");
            int length = con.getContentLength();
            if (length > limit) throw new IOException();
            MessageDigest sha = MessageDigest.getInstance("SHA-256");
            try (InputStream in = con.getInputStream();
                 OutputStream out = new java.security.DigestOutputStream(new FileOutputStream(file), sha)) {
                byte[] buffer = new byte[16384];
                for (int count; (count = in.read(buffer)) != -1;) {
                    limit -= count;
                    if (limit < 0 || Thread.currentThread().isInterrupted() ||
                        android.os.SystemClock.elapsedRealtime() > deadline) throw new IOException();
                    out.write(buffer, 0, count);
                }
            }
            if (file.length() == 0 || (length >= 0 && length != file.length())) throw new IOException();
            return sha.digest();
        } finally { con.disconnect(); }
    }
}
