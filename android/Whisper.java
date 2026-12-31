package org.ebe.host;

import android.content.Context;
import java.io.*;
import java.nio.charset.StandardCharsets;

// Confined to the speech worker. Never initialize a model on the UI thread.
final class Whisper {
    static { System.loadLibrary("mycospeech"); }
    private static native long load(String path);
    private static native byte[] decode(long handle, short[] audio);
    private static native void free(long handle);
    private long handle;

    Whisper(File file) throws IOException {
        handle=load(file.getAbsolutePath());
        if(handle==0)throw new IOException("Whisper model unavailable");
    }
    static File model(Context app) throws IOException {
        String name="ggml-tiny.en-q5_1.bin";
        File model=new File(app.getCacheDir(),"c77c5766-"+name);
        try(InputStream in=app.getAssets().open(name)){
            int length=in.available();
            if(model.length()==length && length>0)return model;
            File part=File.createTempFile("tiny-", ".part",app.getCacheDir());
            try{
                try(OutputStream out=new FileOutputStream(part)){
                    byte[] buf=new byte[65536];
                    for(int n;(n=in.read(buf))!=-1;)out.write(buf,0,n);
                }
                if(part.length()!=length || !part.renameTo(model))throw new IOException();
            }finally{part.delete();}
        }
        return model;
    }
    String transcribe(short[] audio) throws IOException {
        byte[] result=decode(handle,audio);
        if(result==null)throw new IOException("Transcription failed");
        return new String(result,StandardCharsets.UTF_8).trim();
    }
    void close(){if(handle!=0)free(handle);handle=0;}
}
