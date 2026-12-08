package ar.laboticaria.nativa;

import android.content.ContentProvider;
import android.content.ContentValues;
import android.database.Cursor;
import android.net.Uri;
import android.os.ParcelFileDescriptor;

import java.io.File;
import java.io.FileNotFoundException;
import java.io.IOException;

/**
 * Entrega nucleo.log a otra app (para compartirlo) sin AndroidX ni FileProvider. No está exportado:
 * solo se llega a él con un permiso temporal de lectura que da la propia app al compartir.
 * Solo sirve un archivo: content://ar.laboticaria.nativa.registro/nucleo.log
 */
public class RegistroProveedor extends ContentProvider {
    static final String AUTORIDAD = "ar.laboticaria.nativa.registro";
    static final String RUTA = "/" + Registro.NOMBRE;

    @Override
    public boolean onCreate() {
        return true;
    }

    @Override
    public ParcelFileDescriptor openFile(Uri uri, String modo) throws FileNotFoundException {
        if (!RUTA.equals(uri.getPath()) || !"r".equals(modo)) throw new FileNotFoundException();
        File f = Registro.archivo(getContext());
        if (!f.exists()) {
            try {
                f.createNewFile();
            } catch (IOException ignorado) {
                throw new FileNotFoundException();
            }
        }
        return ParcelFileDescriptor.open(f, ParcelFileDescriptor.MODE_READ_ONLY);
    }

    @Override
    public Cursor query(Uri uri, String[] columnas, String seleccion, String[] argumentos, String orden) {
        return null;
    }

    @Override
    public String getType(Uri uri) {
        return "text/plain";
    }

    @Override
    public Uri insert(Uri uri, ContentValues valores) {
        return null;
    }

    @Override
    public int delete(Uri uri, String seleccion, String[] argumentos) {
        return 0;
    }

    @Override
    public int update(Uri uri, ContentValues valores, String seleccion, String[] argumentos) {
        return 0;
    }
}
