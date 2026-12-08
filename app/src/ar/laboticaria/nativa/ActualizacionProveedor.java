package ar.laboticaria.nativa;

import android.content.ContentProvider;
import android.content.ContentValues;
import android.content.Context;
import android.database.Cursor;
import android.net.Uri;
import android.os.ParcelFileDescriptor;

import java.io.File;
import java.io.FileNotFoundException;

/**
 * Entrega el APK de la actualización descargada al instalador del sistema, con permiso temporal de
 * lectura (igual que RegistroProveedor). No está exportado. Solo sirve un archivo:
 * content://ar.laboticaria.nativa.actualizacion/la-boticaria.apk
 */
public class ActualizacionProveedor extends ContentProvider {
    static final String AUTORIDAD = "ar.laboticaria.nativa.actualizacion";

    static File carpeta(Context c) {
        return new File(c.getCacheDir(), "actualizacion");
    }

    static Uri uri() {
        return Uri.parse("content://" + AUTORIDAD + "/" + Actualizaciones.NOMBRE_APK);
    }

    @Override
    public boolean onCreate() {
        return true;
    }

    @Override
    public ParcelFileDescriptor openFile(Uri uri, String modo) throws FileNotFoundException {
        if (!("/" + Actualizaciones.NOMBRE_APK).equals(uri.getPath()) || !"r".equals(modo)) {
            throw new FileNotFoundException();
        }
        File f = new File(carpeta(getContext()), Actualizaciones.NOMBRE_APK);
        return ParcelFileDescriptor.open(f, ParcelFileDescriptor.MODE_READ_ONLY);
    }

    @Override
    public Cursor query(Uri uri, String[] columnas, String seleccion, String[] argumentos, String orden) {
        return null;
    }

    @Override
    public String getType(Uri uri) {
        return "application/vnd.android.package-archive";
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
