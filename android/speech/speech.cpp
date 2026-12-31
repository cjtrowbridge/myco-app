// Apparat Whisper settings. The single decoder worker owns this context.
#include "whisper.h"
#include <jni.h>
#include <string>
#include <vector>

static void quiet(enum ggml_log_level, const char *, void *) {}
extern "C" JNIEXPORT jlong JNICALL Java_org_ebe_host_Whisper_load(JNIEnv *env,jclass,jstring file){
    whisper_log_set(quiet,nullptr);
    auto config=whisper_context_default_params();
    config.use_gpu=false;
    auto path=env->GetStringUTFChars(file,nullptr);
    auto ctx=whisper_init_from_file_with_params(path,config);
    env->ReleaseStringUTFChars(file,path);
    return reinterpret_cast<jlong>(ctx);
}
extern "C" JNIEXPORT void JNICALL Java_org_ebe_host_Whisper_free(JNIEnv *,jclass,jlong handle){
    whisper_free(reinterpret_cast<whisper_context *>(handle));
}
extern "C" JNIEXPORT jbyteArray JNICALL Java_org_ebe_host_Whisper_decode(JNIEnv *env,jclass,jlong handle,jshortArray samples){
    auto ctx=reinterpret_cast<whisper_context *>(handle);
    int n=env->GetArrayLength(samples);
    if (!ctx || n>30*WHISPER_SAMPLE_RATE) return nullptr;
    std::vector<float> pcm(n);
    double energy=0;
    auto in=env->GetShortArrayElements(samples,nullptr);
    for(int i=0;i<n;i++){
        pcm[i]=in[i]/32768.f;
        energy+=pcm[i]*pcm[i];
    }
    env->ReleaseShortArrayElements(samples,in,JNI_ABORT);
    if(n<WHISPER_SAMPLE_RATE/4 || energy<n*0.00000025)return env->NewByteArray(0);
    auto p=whisper_full_default_params(WHISPER_SAMPLING_GREEDY);
    p.n_threads=4;
    p.no_context=true;
    p.no_timestamps=true;
    p.print_progress=p.print_realtime=p.print_timestamps=false;
    p.suppress_nst=true;
    p.language="en";
    if(whisper_full(ctx,p,pcm.data(),n)!=0)return nullptr;
    std::string text;
    for(int i=0;i<whisper_full_n_segments(ctx);i++)text+=whisper_full_get_segment_text(ctx,i);
    auto out=env->NewByteArray(text.size());
    env->SetByteArrayRegion(out,0,text.size(),reinterpret_cast<const jbyte*>(text.data()));
    return out;
}
