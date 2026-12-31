package org.ebe.host;

import android.media.*;
import android.widget.EditText;
import java.io.*;
import java.nio.*;
import java.util.Arrays;
import java.util.concurrent.*;
import org.ebe.mobilegame.Mobilegame;

// A single bounded PCM stream drives both the level display and the decoder.
// Only memo mode writes audio. All callbacks are scoped to one capture.
final class SpeechInput {
    static final int RATE=16000;
    private final MainActivity app;
    private final ExecutorService capture=Executors.newSingleThreadExecutor();
    private final ExecutorService decoder=Executors.newSingleThreadExecutor();
    private Whisper whisper;
    private Take current;

    SpeechInput(MainActivity activity){app=activity;}

    void start(File memo, EditText field){
        if(current!=null)return;
        current=new Take(memo,field);
        capture.execute(current);
    }
    void stop(){
        if(current!=null && !current.stopped){
            current.stopped=true;
            Mobilegame.action("voice-status","Finishing…");
        }
    }
    void leave(boolean cancel){
        Take t=current;
        current=null;
        if(t!=null){
            t.cancelled=cancel;
            t.detached=true;
            t.stopped=true;
        }
    }
    void close(){
        leave(false);
        capture.execute(()->{
            decoder.execute(()->{if(whisper!=null)whisper.close();});
            decoder.shutdown();
        });
        capture.shutdown();
    }

    private final class Take implements Runnable {
        final File memo;
        final EditText field;
        volatile boolean stopped,cancelled,detached,failed;
        String transcript="";
        Take(File file, EditText editor){memo=file;field=editor;}

        void emit(String id,String value){
            app.runOnUiThread(()->{if(current==this)Mobilegame.action(id,value);});
        }
        void chunk(short[] pcm,int used){
            if(used<RATE/4 || detached || failed)return;
            short[] samples=Arrays.copyOf(pcm,used);
            decoder.execute(()->{
                if(detached || failed)return;
                try{
                    if(whisper==null)whisper=new Whisper(Whisper.model(app));
                    String words=whisper.transcribe(samples);
                    if(words.isEmpty() || detached)return;
                    app.runOnUiThread(()->{
                        if(current!=this)return;
                        if(field!=null){
                            if(!field.isAttachedToWindow())return;
                            int a=Math.max(0,field.getSelectionStart()),b=Math.max(0,field.getSelectionEnd());
                            int start=Math.min(a,b);
                            String space=start>0 && !Character.isWhitespace(field.getText().charAt(start-1))?" ":"";
                            field.getText().replace(start,Math.max(a,b),space+words);
                        }else{
                            transcript=(transcript+" "+words).trim();
                            Mobilegame.action("transcript",transcript);
                            saveTranscript(memo,transcript);
                        }
                    });
                }catch(IOException|RuntimeException|LinkageError e){
                    failed=true;
                    if(field!=null)stopped=true;
                    emit("speech-error",whisper==null?"Cannot load Whisper. Check free storage.":"Whisper could not decode the audio. Record again.");
                }
            });
        }

        public void run(){
            AudioRecord input=null;
            File part=memo==null?null:new File(memo+".part");
            int total=0;
            boolean success=false;
            String problem="Cannot create the memo file. Check free storage.";
            try(RandomAccessFile out=part==null?null:new RandomAccessFile(part,"rw")){
                if(out!=null){out.setLength(0);out.seek(44);}
                if(stopped)return;
                int min=AudioRecord.getMinBufferSize(RATE,AudioFormat.CHANNEL_IN_MONO,AudioFormat.ENCODING_PCM_16BIT);
                if(min<0){problem="Device rejected 16 kHz microphone input.";throw new IOException();}
                problem="Cannot start the microphone. Check permission or other recording apps.";
                input=new AudioRecord(MediaRecorder.AudioSource.MIC,RATE,AudioFormat.CHANNEL_IN_MONO,
                    AudioFormat.ENCODING_PCM_16BIT,Math.max(min,8192));
                input.startRecording();
                if(input.getRecordingState()!=AudioRecord.RECORDSTATE_RECORDING)throw new IOException();
                emit("voice-status",memo==null?"Listening…":"Recording…");
                short[] frame=new short[1280],pcm=new short[4*RATE];
                ByteBuffer bytes=ByteBuffer.allocate(frame.length*2).order(ByteOrder.LITTLE_ENDIAN);
                int used=0,quiet=0;
                while(!stopped && total<120*RATE){
                    problem="Microphone input stopped. Check other recording apps.";
                    int n=input.read(frame,0,Math.min(frame.length,120*RATE-total));
                    if(n<=0){problem="Microphone read error "+n+". Restart recording.";throw new IOException();}
                    int peak=0;
                    for(int i=0;i<n;i++)peak=Math.max(peak,Math.abs((int)frame[i]));
                    emit("level",Integer.toString(peak));
                    if(out!=null){
                        bytes.clear();
                        bytes.asShortBuffer().put(frame,0,n);
                        problem="Cannot write audio. Check free storage.";
                        out.write(bytes.array(),0,n*2);
                    }
                    total+=n;
                    if(used+n>pcm.length){chunk(pcm,used);used=0;}
                    System.arraycopy(frame,0,pcm,used,n);
                    used+=n;
                    quiet=peak<400?quiet+n:0;
                    if(used>=RATE && (quiet>=RATE/3 || (used>RATE*3 && quiet>=RATE/12))){chunk(pcm,used);used=quiet=0;}
                }
                problem="Cannot stop microphone capture. Restart recording.";
                input.stop();
                emit("voice-status","Finishing…");
                chunk(pcm,used);
                problem="Cannot finish the memo file. Check free storage.";
                if(out!=null){out.seek(0);out.write(header(total*2));}
                success=total>0;
                if(!success)problem="No audio captured. Record a longer clip.";
            }catch(SecurityException e){problem="Android blocked recording. Check microphone permission.";success=false;}
            catch(IOException|RuntimeException e){success=false;}
            finally{
                if(input!=null)input.release();
                boolean ok=success && !cancelled;
                if(part!=null){
                    if(ok && !part.renameTo(memo)){ok=false;problem="Cannot save the memo in app storage. Check free space.";}
                    final String reason=problem;
                    if(!ok)part.delete();
                    if(cancelled)memo.delete();
                    if(detached && !cancelled)app.runOnUiThread(()->{
                        Mobilegame.action("drafts-changed","");
                        if(!memo.isFile())android.widget.Toast.makeText(app,reason,android.widget.Toast.LENGTH_LONG).show();
                    });
                }
                final boolean saved=ok;
                final String cause=problem;
                decoder.execute(()->app.runOnUiThread(()->{
                    if(current!=this)return;
                    current=null;
                    if(saved && memo!=null)Mobilegame.action("voice-ready",memo.getName());
                    else Mobilegame.action("voice-status",!saved?cause:"");
                    // The text watcher may already have scheduled a frame. Wake the
                    // on-demand renderer after that frame to show the final state.
                    app.getWindow().getDecorView().postOnAnimation(Mobilegame::requestFrame);
                }));
            }
        }
    }

    static void saveTranscript(File memo,String text){
        File target=new File(memo.getParent(),memo.getName().replace("-0.wav","-1.txt"));
        android.util.AtomicFile file=new android.util.AtomicFile(target);
        FileOutputStream stream=null;
        try{
            stream=file.startWrite();
            stream.write(text.getBytes("UTF-8"));
            file.finishWrite(stream);
        }catch(IOException e){file.failWrite(stream);Mobilegame.action("speech-error","Cannot write transcript. Check free storage.");}
    }
    static byte[] header(int bytes){
        return ByteBuffer.allocate(44).order(ByteOrder.LITTLE_ENDIAN)
            .putInt(0x46464952).putInt(bytes+36).putInt(0x45564157).putInt(0x20746d66).putInt(16)
            .putShort((short)1).putShort((short)1).putInt(RATE).putInt(RATE*2)
            .putShort((short)2).putShort((short)16).putInt(0x61746164).putInt(bytes).array();
    }
}
