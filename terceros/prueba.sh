#!/system/bin/sh
# Prueba de viabilidad: binarios de youtubedl-android 0.18.1 (arm64-v8a) lanzados a mano.
. /data/local/tmp/boticaria-prueba/env.sh
cd $TMPDIR

echo "===== a) ffmpeg -version"
$FF -version 2>&1

echo "===== b) codificadores / muxers / filtros"
$FF -hide_banner -encoders > enc.txt 2>&1
$FF -hide_banner -muxers > mux.txt 2>&1
$FF -hide_banner -filters > flt.txt 2>&1
for e in libwebp libwebp_anim libx264 libopus aac libmp3lame gif png mjpeg; do
  if grep -q " $e " enc.txt; then echo "ENCODER SI $e"; else echo "ENCODER NO $e"; fi
done
for m in webp ogg mp4 mp3 gif; do
  r=$(awk -v m=$m '$1 ~ /E/ { n=split($2,a,","); for(i=1;i<=n;i++) if(a[i]==m) f=1 } END { print (f ? "SI" : "NO") }' mux.txt)
  echo "MUXER $r $m"
done
for f in fps scale pad crop format drawtext; do
  r=$(awk -v f=$f '$2==f {x=1} END { print (x ? "SI" : "NO") }' flt.txt)
  echo "FILTRO $r $f"
done

echo "===== c) prueba real"
echo "-- generar entrada.mp4"
time $FF -y -hide_banner -loglevel error -f lavfi -i testsrc=duration=3:size=640x360:rate=30 -f lavfi -i sine=frequency=440:duration=3 -c:v libx264 -c:a aac entrada.mp4; echo "rc=$?"
ls -l entrada.mp4

echo "-- c1 sticker animado"
time $FF -y -i entrada.mp4 -t 6 -an -vf "fps=15,scale=512:512:force_original_aspect_ratio=decrease:flags=lanczos,format=rgba,pad=512:512:(ow-iw)/2:(oh-ih)/2:color=0x00000000" -c:v libwebp -loop 0 -q:v 60 -compression_level 6 -preset default sticker.webp > c1.log 2>&1; echo "rc=$?"
tail -3 c1.log; ls -l sticker.webp

echo "-- c2 audio sticker"
time $FF -y -i entrada.mp4 -vn -t 12 -c:a libopus -b:a 32k -ac 1 -avoid_negative_ts make_zero audio.ogg > c2.log 2>&1; echo "rc=$?"
tail -3 c2.log; ls -l audio.ogg

echo "-- c3 video circular"
time $FF -y -hide_banner -loglevel error -i entrada.mp4 -t 120 -map 0:v:0 -vf "crop=min(iw\,ih):min(iw\,ih),scale=480:480,fps=30,format=yuv420p" -c:v libx264 -profile:v baseline -level:v 3.1 -pix_fmt yuv420p -preset veryfast -crf 26 -map 0:a:0 -c:a aac -b:a 64k -ar 44100 -ac 1 -movflags +faststart circular.mp4 > c3.log 2>&1; echo "rc=$?"
tail -3 c3.log; ls -l circular.mp4

echo "===== d) python + yt-dlp"
echo "-- yt-dlp --version"
time $PY $YTDLP --version 2>&1; echo "rc=$?"
echo "-- extraccion JSON sin descargar"
time $PY $YTDLP --dump-single-json --no-playlist --skip-download "https://www.youtube.com/watch?v=jNQXAC9IVRw" > ytdlp.json 2> ytdlp.err; echo "rc=$?"
ls -l ytdlp.json
head -c 300 ytdlp.json; echo
echo "-- stderr yt-dlp (ultimas lineas)"
tail -5 ytdlp.err
echo "===== fin"
