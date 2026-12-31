# Deliver Android builds from main

The owner requests the Apparat and stmpck workflow for each verified build. The Android host owns A18 development checks. Fetch the tracked arm64 latest.apk on a worker, compare with the installed file and reject oversized, unsigned, foreign or older builds. Preserve user confirmation before installation. Verify the build and signing identity, push the APK with its source and compare public bytes with the local file. Stop there for development delivery. Full installer qualification remains open.
