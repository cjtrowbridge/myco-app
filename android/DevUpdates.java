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
import org.json.JSONObject;
import org.json.JSONArray;
import java.io.*;
import java.net.URL;
import java.security.MessageDigest;
import java.util.Arrays;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import javax.net.ssl.HttpsURLConnection;

// Only enabled by the development packager. No API credentials or local identifiers.
final class DevUpdates {
    static final String CHANNEL = "https://api.github.com/repos/cjtrowbridge/myco-app/releases/latest";
    private final MainActivity activity;
    private final ExecutorService worker = Executors.newSingleThreadExecutor();
    private final int installed;
    private boolean checking, downloading, closed, visible;
    private Candidate offer;
    private AlertDialog prompt;

    DevUpdates(MainActivity activity) {
        this.activity = activity;
        try {
            PackageInfo info = activity.getPackageManager().getPackageInfo(
                activity.getPackageName(), PackageManager.GET_META_DATA);
            installed = info.versionCode;
        } catch (PackageManager.NameNotFoundException e) { throw new IllegalStateException(e); }
    }

    static final class Candidate {
        final int version, bytes;
        final String url, digest;
        Candidate(int code, JSONObject asset) throws Exception {
            version = code;
            url = asset.getString("browser_download_url");
            digest = asset.getString("digest");
            long size = asset.getLong("size");
            if (!digest.matches("sha256:[a-f0-9]{64}") || size <= 0 || size > 64L*1024*1024
                || !url.startsWith("https://github.com/cjtrowbridge/myco-app/releases/download/"))
                throw new IOException();
            bytes = (int) size;
        }
    }

    // UI state belongs to the Android main thread.
    void check(String reason) {
        if (closed || downloading) return;
        Log.i("MycoUpdate", reason + (checking ? " joined active check" : " checking"));
        if (checking) return;
        checking = true;
        offer = null;
        status("Checking GitHub…");
        worker.execute(() -> {
            try {
                ByteArrayOutputStream body = new ByteArrayOutputStream();
                int code = fetch(CHANNEL, body, 512*1024);
                if (code == 404) { finish(null, "No public release found"); return; }
                if (code != 200) throw new IOException();
                JSONArray assets = new JSONObject(body.toString("UTF-8")).getJSONArray("assets");
                for (int i=0; i<assets.length(); i++) {
                    JSONObject asset = assets.getJSONObject(i);
                    String name = asset.getString("name");
                    if (!name.matches("myco-[1-9][0-9]{0,9}\\.apk")) continue;
                    int codeOnServer = Integer.parseInt(name.substring(5, name.length()-4));
                    if (codeOnServer <= installed) finish(null, "No newer build");
                    else finish(new Candidate(codeOnServer, asset), "Build "+codeOnServer+" available");
                    return;
                }
                finish(null, "No compatible APK found");
            } catch (Exception e) { finish(null,"Check unavailable · retry later"); }
        });
    }

    private void status(String value) {
        Mobilegame.action("update-status",installed+" · "+value);
    }

    private void finish(Candidate next, String message) {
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
        if (offer == null || !visible || closed || prompt != null) return;
        Candidate candidate = offer;
        offer = null;
        prompt = new AlertDialog.Builder(activity).setTitle("Myco update available")
            .setMessage("Download build "+candidate.version+" from GitHub? ("+
                        ((candidate.bytes+999)/1000)+" KB) Android will ask before installing.")
            .setNegativeButton("Later",null)
            .setPositiveButton("Download",(d,w)->download(candidate))
            .setOnDismissListener(d->prompt=null).show();
    }

    private void download(Candidate candidate) {
        if (closed || downloading) return;
        if (Build.VERSION.SDK_INT >= 26 && !activity.getPackageManager().canRequestPackageInstalls()) {
            status("Allow installs, then check again");
            activity.startActivity(new Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,
                Uri.parse("package:"+activity.getPackageName())));
            return;
        }
        downloading = true;
        status("Downloading…");
        worker.execute(() -> {
            File file = new File(activity.getCacheDir(),"update.apk");
            try {
                MessageDigest sha = MessageDigest.getInstance("SHA-256");
                try (OutputStream out = new java.security.DigestOutputStream(new FileOutputStream(file),sha)) {
                    if (fetch(candidate.url,out,candidate.bytes)!=200) throw new IOException();
                }
                StringBuilder digest = new StringBuilder("sha256:");
                for (byte b:sha.digest()) digest.append(String.format("%02x",b&255));
                if (file.length()!=candidate.bytes || !candidate.digest.equals(digest.toString())) throw new IOException();
                verify(activity, file, installed, candidate.version);
                activity.runOnUiThread(() -> {
                    downloading=false;
                    if (closed) return;
                    if (!visible) {status("Check again to install"); return;}
                    try {
                        Intent install = new Intent(Intent.ACTION_VIEW)
                           .setDataAndType(Uri.parse("content://"+activity.getPackageName()+".updates/update.apk"), UpdateFile.TYPE)
                           .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
                        activity.startActivity(install);
                        status("Installer opened");
                    } catch (RuntimeException e) {status("Installer unavailable");}
                });
            } catch (Exception e) {
                file.delete();
                activity.runOnUiThread(()->{
                    downloading=false;
                    if(!closed) status("Update failed · check again");
                });
            }
        });
    }

    static void verify(MainActivity app, File file, int installed, int expected) throws Exception {
        PackageManager pm = app.getPackageManager();
        PackageInfo mine = pm.getPackageInfo(app.getPackageName(), PackageManager.GET_SIGNATURES);
        PackageInfo apk = pm.getPackageArchiveInfo(file.getPath(),PackageManager.GET_SIGNATURES);
        if (apk==null || !mine.packageName.equals(apk.packageName) || expected<=installed ||
            apk.versionCode!=expected || mine.signatures==null || mine.signatures.length!=1 ||
            !Arrays.equals(mine.signatures,apk.signatures)) throw new IOException();
    }

    private static int fetch(String location,OutputStream out,int remaining) throws Exception {
        URL url = new URL(location);
        long deadline = android.os.SystemClock.elapsedRealtime()+90000;
        for(int n=0;n<4;n++){
            String host=url.getHost();
            if (!"https".equals(url.getProtocol()) || url.getUserInfo()!=null ||
                (url.getPort()!=-1 && url.getPort()!=443) ||
                !(host.equals("api.github.com")||host.equals("github.com")||
                  host.equals("release-assets.githubusercontent.com")||host.equals("objects.githubusercontent.com")))
                throw new IOException();
            HttpsURLConnection con=(HttpsURLConnection)url.openConnection();
            try {
                con.setConnectTimeout(8000);
                con.setReadTimeout(10000);
                con.setInstanceFollowRedirects(false);
                con.setRequestProperty("User-Agent","Myco-Development");
                int code=con.getResponseCode();
                if(code==301||code==302||code==307||code==308){
                    url=new URL(url,con.getHeaderField("Location"));
                    continue;
                }
                if(code!=200)return code;
                try(InputStream in=con.getInputStream()){
                    byte[] buffer=new byte[16384];
                    for(int count;(count=in.read(buffer))!=-1;){
                        remaining-=count;
                        if(remaining<0 || Thread.currentThread().isInterrupted() ||
                            android.os.SystemClock.elapsedRealtime()>deadline) throw new IOException();
                        out.write(buffer,0,count);
                    }
                }
                return code;
            } finally {con.disconnect();}
        }
        throw new IOException();
    }
}
