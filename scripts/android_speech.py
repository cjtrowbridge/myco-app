"""Build Apparat's pinned offline speech dependencies for Android arm64."""
import hashlib
import shutil
from pathlib import Path
from pocket_assets import prepare as pocket

ROOT = Path(__file__).resolve().parents[1]


def native(run, ndk):
    cmake = shutil.which("cmake") or ROOT/".tools/cmake/cmake/data/bin/cmake"
    dest = ROOT/".tools/whisper-arm64"
    run(cmake, "-S", ROOT/"android/speech", "-B", dest,
        f"-DCMAKE_TOOLCHAIN_FILE={ndk}/build/cmake/android.toolchain.cmake",
        "-DANDROID_ABI=arm64-v8a", "-DANDROID_PLATFORM=android-23",
        "-DANDROID_STL=c++_static", "-DCMAKE_BUILD_TYPE=Release")
    run(cmake, "--build", dest, "--target", "mycospeech", "--parallel", "6")
    return dest/"libmycospeech.so"


def prepare(run, ndk, work, aar):
    source = ROOT/"android/speech"
    model = source/"ggml-tiny.en-q5_1.bin"
    if hashlib.sha256(model.read_bytes()).hexdigest() != "c77c5766f1cef09b6b7d47f21b546cbddd4157886b3b5d6d4f709e91e66c7c2b":
        raise ValueError("Bundled Whisper Tiny English digest mismatch")
    libs = aar/"jni/arm64-v8a"
    shutil.copy(native(run, ndk), libs)
    jar = pocket(work, libs)
    assets = aar/"assets"
    shutil.copytree(work/"apk/assets", assets, dirs_exist_ok=True)
    for file in (model, source/"LICENSE-whisper", source/"LICENSE-weights", source/"NOTICE"):
        shutil.copy(file, assets)
    return jar
