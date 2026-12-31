package org.ebe.host;

import android.Manifest;
import android.content.pm.PackageManager;
import android.media.MediaPlayer;
import android.widget.EditText;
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
    private String draftId;
    private final SpeechInput speech;
    private final ChatPlayer tts;
    private MediaPlayer player;
    private String playing;
    private boolean active;

    VoiceMemos(MainActivity app) {
        this.app=app;
        recoverMemos(new File(app.draftDir()));
        speech=new SpeechInput(app);
        tts=new ChatPlayer(app);
        dir=new File(app.getCacheDir(),"voice-memos");
        dir.mkdirs();
        File[] stale=dir.listFiles();
        if(stale!=null) for(File file:stale) file.delete();
    }


    // Interrupted recordings may lack a final WAV header after process death.
    static void recoverMemos(File dir){
        File[] parts=dir.listFiles((parent,name)->name.matches("draft-[0-9a-f]{24}-0[.]wav[.]part"));
        if(parts==null)return;
        for(File part:parts){
            int bytes=(int)part.length()-44;
            if(bytes<=0){part.delete();continue;}
            File target=new File(dir,part.getName().replace(".part",""));
            if(target.exists())continue;
            try(java.io.RandomAccessFile out=new java.io.RandomAccessFile(part,"rw")){
                out.write(SpeechInput.header(bytes));
                part.renameTo(target);
            }catch(IOException ignored){ /* Leave intact for the next launch. */ }
        }
    }

    void command(String action){
        if(action.startsWith("open:")){
            speech.leave(false);
            stopPlay();
            draftId=action.substring(5);
            draft=new File(app.draftDir(),"draft-"+draftId+"-0.wav");
            return;
        }
        if(action.startsWith("play:")){play(posted.get(action.substring(5)));return;}
        switch(action){
            case "record": case "dictate":
                if(!active || draft==null)return;
                stopPlay();
                if(app.checkSelfPermission(Manifest.permission.RECORD_AUDIO)!=PackageManager.PERMISSION_GRANTED){
                    app.requestPermissions(new String[]{Manifest.permission.RECORD_AUDIO},42);
                    return;
                }
                if(action.equals("dictate")){
                    EditText field=app.postField();
                    if(field!=null)speech.start(null,field);
                }else speech.start(draft,null);
                break;
            case "stop-record": speech.stop();break;
            case "read":
                EditText field=app.postField();
                if(field!=null)tts.play(tts.playing()?"":field.getText().toString());
                break;
            case "preview":play(draft);break;
            case "leave":case "cancel":case "discard":case "keep":
                stopPlay();
                boolean cancel=action.equals("cancel")||action.equals("discard");
                speech.leave(cancel);
                if(draft!=null){
                    File words=new File(draft.getParent(),draft.getName().replace("-0.wav","-1.txt"));
                    if(cancel){draft.delete();words.delete();}
                    if(action.equals("keep")){
                        File saved=new File(dir,draft.getName());
                        if(draft.renameTo(saved)){
                            posted.put(saved.getName(),saved);
                            words.delete();
                        }else posted.put(draft.getName(),draft);
                    }
                    if(!action.equals("discard"))draft=null;
                }
                break;
        }
    }

    private void play(File file){
        if(!active)return;
        boolean same=file!=null && file.getName().equals(playing);
        stopPlay();
        if(same)return;
        if(file==null || !file.isFile()){unavailable("Audio file missing. Check the saved draft.");return;}
        try{
            player=new MediaPlayer();
            playing=file.getName();
            player.setDataSource(file.getAbsolutePath());
            player.setOnPreparedListener(p->{if(p==player)p.start();});
            player.setOnCompletionListener(p->{if(p==player)stopPlay();});
            player.setOnErrorListener((p,what,extra)->{if(p==player)unavailable("Android playback error "+what+" ("+extra+"). Check the audio file.");return true;});
            player.prepareAsync();
            Mobilegame.action("playing",playing);
        }catch(IOException | RuntimeException e){unavailable("Cannot open the audio file ("+e.getClass().getSimpleName()+").");}
    }

    private void unavailable(String cause){
        stopPlay();
        Toast.makeText(app,cause,Toast.LENGTH_LONG).show();
    }
    private void stopPlay(){
        tts.play("");
        if(player==null)return;
        player.release();
        player=null;
        playing=null;
        Mobilegame.action("playing","");
    }
    void resume(){active=true;}
    void pause(){
        active=false;
        EditText field=app.postField();
        if(field!=null && draft!=null){
            try {
                // Queued game actions may not run until after Activity.resume.
                Mobilegame.saveDraft(app.draftDir(),draftId,field.getText().toString());
            } catch(Exception e) {
                Toast.makeText(app,"Cannot write the draft to app storage. Check free space.",Toast.LENGTH_LONG).show();
            }
        }
        stopPlay();
        if(field!=null){
            speech.leave(false);
            Mobilegame.action("voice-status","");
        }else speech.stop();
    }
    void close(){
        stopPlay();
        speech.close();
        tts.close();
        for(File f:posted.values())if(f.getParentFile().equals(dir))f.delete();
        posted.clear();
    }
}
