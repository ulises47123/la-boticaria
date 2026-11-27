// El bot hace `import ffmpegPath from 'ffmpeg-static'` y recibe la ruta del programa.
// En la PC ese paquete trae un ffmpeg.exe; acá se devuelve el ffmpeg de Termux (pkg install ffmpeg).
// BOT_FFMPEG permite indicar otro (se usa para probar esta copia en la PC).
import { existsSync } from 'node:fs'

const DE_TERMUX = '/data/data/com.termux/files/usr/bin/ffmpeg'
export default process.env.BOT_FFMPEG || (existsSync(DE_TERMUX) ? DE_TERMUX : 'ffmpeg')
