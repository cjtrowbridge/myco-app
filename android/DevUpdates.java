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
            String stage="creating the temporary APK";
            try {
                partial = File.createTempFile("myco-", ".part", activity.getCacheDir());
                android.content.SharedPreferences prefs=activity.getSharedPreferences("updates",0);
                String tag=prefs.getInt("installed",0)==installed?prefs.getString("etag",null):null;
                stage="downloading the APK from GitHub";
                byte[] digest = download(partial,tag);
                if(digest==null){finish(0,"No newer build");return;}
                stage="reading the installed APK";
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
                stage="checking the APK signature and version";
                int version = verify(partial);
                if(version<=installed){
                    finish(0,version<installed ? "GitHub returned older build "+version+". Check again after the cache refreshes."
                        : "Build "+version+" has different contents but the same version. Wait for a newer build.");
                    return;
                }
                stage="saving the verified APK";
                if (!partial.renameTo(new File(activity.getCacheDir(), "update.apk")))
                    throw new UpdateProblem("Cannot save the verified APK. Check free device storage.");
                finish(version, "Build " + version + " available");
            } catch (Exception e) {
                finish(0, UpdateProblem.explain(e,stage));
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
                status("Android has blocked installs from Myco. Allow this source, then check again.");
                activity.startActivity(new Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,
                    Uri.parse("package:" + activity.getPackageName())));
                return;
            }
            Intent intent = new Intent(Intent.ACTION_VIEW)
                .setDataAndType(Uri.parse("content://" + activity.getPackageName() + ".updates/update.apk"), UpdateFile.TYPE)
                .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
            activity.startActivity(intent);
            status("Installer opened");
        } catch (android.content.ActivityNotFoundException e) {
            status("Android has no installer for this APK. Check the system package installer.");
        } catch (RuntimeException e) { status(UpdateProblem.explain(e,"opening the Android installer")); }
    }

    private int verify(File file) throws Exception {
        PackageManager pm = activity.getPackageManager();
        PackageInfo mine = pm.getPackageInfo(activity.getPackageName(), PackageManager.GET_SIGNATURES);
        PackageInfo apk = pm.getPackageArchiveInfo(file.getPath(), PackageManager.GET_SIGNATURES);
        if (apk == null) throw new UpdateProblem("Android cannot read the downloaded APK. Check for a corrected build.");
        if (!mine.packageName.equals(apk.packageName))
            throw new UpdateProblem("The APK belongs to another app. Installation blocked. Report the download.");
        if (mine.signatures == null || mine.signatures.length != 1)
            throw new UpdateProblem("Cannot verify the installed signing identity. Installation blocked.");
        if (apk.signatures == null || !Arrays.equals(mine.signatures, apk.signatures))
            throw new UpdateProblem("The APK signer does not match installed Myco. Do not install it. Report this build.");
        return apk.versionCode;
    }

    private byte[] download(File file,String tag) throws Exception {
        long received = 0;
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
            UpdateProblem.checkResponse(code);
            responseTag=con.getHeaderField("ETag");
            int length = con.getContentLength();
            UpdateProblem.checkSize(length,UpdateProblem.LIMIT);
            if(length>file.getParentFile().getUsableSpace())
                throw new UpdateProblem("Not enough storage for the APK. Free at least "+((length+1048575)/1048576)+" MiB and retry.");
            MessageDigest sha = MessageDigest.getInstance("SHA-256");
            try (InputStream in = con.getInputStream();
                 OutputStream out = new java.security.DigestOutputStream(new FileOutputStream(file), sha)) {
                byte[] buffer = new byte[16384];
                for (int count; (count = in.read(buffer)) != -1;) {
                    received+=count;
                    UpdateProblem.checkSize(received,UpdateProblem.LIMIT);
                    if (Thread.currentThread().isInterrupted()) throw new UpdateProblem("Download interrupted. Check again.");
                    if (android.os.SystemClock.elapsedRealtime()>deadline)
                        throw new UpdateProblem("Download exceeded 15 minutes. Retry on a faster connection.");
                    try { out.write(buffer,0,count); }
                    catch(IOException e){throw new UpdateProblem("Cannot write the APK to app storage. Check free space.");}
                }
            }
            if(received==0)throw new UpdateProblem("GitHub sent an empty APK. Check for a corrected build.");
            if(length>=0 && received!=length)
                throw new UpdateProblem("Incomplete APK. Got "+received+" of "+length+" bytes. Reconnect and retry.");
            return sha.digest();
        } finally { con.disconnect(); }
    }
}
