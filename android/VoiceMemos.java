package org.ebe.host;

import android.Manifest;
import android.content.pm.PackageManager;
import android.media.MediaPlayer;
import android.media.MediaRecorder;
import android.widget.Toast;
import java.io.File;
import java.io.IOException;
import java.util.HashMap;
import org.ebe.mobilegame.Mobilegame;

// Main-thread owner. Only the explicit Record action may start capture.
final class VoiceMemos {
    private final MainActivity app;
    private final File dir;
    private final HashMap<String,File> posted=new HashMap<>();
    private File draft;
    private MediaRecorder recorder;
    private MediaPlayer player;
    private String playing;
    private boolean active;

    VoiceMemos(MainActivity app) {
        this.app=app;
        dir=new File(app.getCacheDir(),"voice-memos");
        dir.mkdirs();
        File[] stale=dir.listFiles();
        if(stale!=null) for(File file:stale) file.delete();
    }
    private void status(String text){ Mobilegame.action("voice-status",text); }

    void command(String action){
        if(action.startsWith("play:")){play(posted.get(action.substring(5)));return;}
        switch(action){
            case "record": record(); break;
            case "stop-record": finish(); break;
            case "preview": play(draft); break;
            case "stop-play": stopPlay(); break;
            case "keep":
                stopPlay();
                if(draft!=null && recorder==null){posted.put(draft.getName(),draft);draft=null;}
                break;
            case "discard": discard(); break;
        }
    }

    private void record(){
        if(!active || draft!=null || recorder!=null)return;
        if(app.checkSelfPermission(Manifest.permission.RECORD_AUDIO)!=PackageManager.PERMISSION_GRANTED){
            app.requestPermissions(new String[]{Manifest.permission.RECORD_AUDIO},42);
            return;
        }
        stopPlay();
        try{
            draft=File.createTempFile("memo-", ".m4a",dir);
            recorder=new MediaRecorder();
            recorder.setAudioSource(MediaRecorder.AudioSource.MIC);
            recorder.setOutputFormat(MediaRecorder.OutputFormat.MPEG_4);
            recorder.setAudioEncoder(MediaRecorder.AudioEncoder.AAC);
            recorder.setAudioSamplingRate(44100);
            recorder.setAudioEncodingBitRate(64000);
            recorder.setOutputFile(draft.getAbsolutePath());
            recorder.setMaxDuration(120000);
            recorder.setOnInfoListener((r,what,extra)->{
                if(r==recorder && what==MediaRecorder.MEDIA_RECORDER_INFO_MAX_DURATION_REACHED)finish();
            });
            recorder.setOnErrorListener((r,what,extra)->{
                if(r==recorder){discard();status("Recording failed. Try again.");}
            });
            recorder.prepare();
            recorder.start();
            status("Recording…");
        }catch(IOException | RuntimeException e){discard();status("Cannot record. Check microphone access.");}
    }

    private void finish(){
        if(recorder==null)return;
        try{
            recorder.stop();
            recorder.release();
            recorder=null;
            Mobilegame.action("voice-ready",draft.getName());
        }catch(RuntimeException e){discard();status("No audio saved. Try again.");}
    }

    private void play(File file){
        if(!active)return;
        boolean same=file!=null && file.getName().equals(playing);
        stopPlay();
        if(same)return;
        if(file==null || !file.isFile()){unavailable();return;}
        try{
            player=new MediaPlayer();
            playing=file.getName();
            player.setDataSource(file.getAbsolutePath());
            player.setOnPreparedListener(p->{if(p==player)p.start();});
            player.setOnCompletionListener(p->{if(p==player)stopPlay();});
            player.setOnErrorListener((p,what,extra)->{if(p==player)unavailable();return true;});
            player.prepareAsync();
            Mobilegame.action("playing",playing);
        }catch(IOException | RuntimeException e){unavailable();}
    }

    private void unavailable(){
        stopPlay();
        Toast.makeText(app,"Voice memo unavailable",Toast.LENGTH_SHORT).show();
    }
    private void stopPlay(){
        if(player==null)return;
        player.release();
        player=null;
        playing=null;
        Mobilegame.action("playing","");
    }
    private void discard(){
        stopPlay();
        if(recorder!=null){recorder.release();recorder=null;}
        if(draft!=null){draft.delete();draft=null;}
    }
    void resume(){active=true;}
    void pause(){
        active=false;
        stopPlay();
        if(recorder!=null){discard();status("Recording interrupted. Try again.");}
    }
    void close(){
        discard();
        for(File f:posted.values())f.delete();
        posted.clear();
    }
}
