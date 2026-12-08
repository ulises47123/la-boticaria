#!/system/bin/sh
# Replica el entorno que pone YoutubeDL.kt / FFmpeg.kt (youtubedl-android 0.18.1)
T=/data/local/tmp/boticaria-prueba
export LD_LIBRARY_PATH=$T/packages/python/usr/lib:$T/packages/ffmpeg/usr/lib
export SSL_CERT_FILE=$T/packages/python/usr/etc/tls/cert.pem
export PYTHONHOME=$T/packages/python/usr
export HOME=$T/packages/python/usr
export TMPDIR=$T/work
export PATH=$PATH:$T/bin
export FF=$T/bin/libffmpeg.so
export FFPROBE=$T/bin/libffprobe.so
export PY=$T/bin/libpython.so
export YTDLP=$T/yt-dlp/yt-dlp
mkdir -p $TMPDIR
