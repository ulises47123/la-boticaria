import java.lang.reflect.Field;
import java.lang.reflect.Method;
import java.util.Arrays;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Set;

/**
 * Prueba en la PC de PlanAlarmas (qué se programa y qué se cancela):
 *   javac -encoding UTF-8 -d <tmp> src/ar/laboticaria/nativa/PlanAlarmas.java tools/pruebas/ProbarAlarmas.java
 *   java -cp <tmp> ProbarAlarmas
 */
public class ProbarAlarmas {
    public static void main(String[] args) throws Exception {
        long ahora = 1_000_000_000L;
        Map<String, Long> archivo = new LinkedHashMap<>();
        archivo.put("futura", ahora + 60_000);
        archivo.put("recien", ahora - 60_000);   // vencida hace poco: todavía suena
        archivo.put("vieja", ahora - 3_600_000); // vencida hace una hora: no
        archivo.put("sonada", ahora - 1_000);    // ya sonó: no se repite

        Class<?> clase = Class.forName("ar.laboticaria.nativa.PlanAlarmas");
        Method armar = clase.getDeclaredMethod("armar", Map.class, Set.class, Set.class, long.class);
        armar.setAccessible(true);
        Object plan = armar.invoke(null, archivo, conjunto("futura", "borrada"), conjunto("sonada"), ahora);

        comprobar("[futura, recien]",
                ((Map<?, ?>) campo(clase, plan, "programar")).keySet().toString());
        comprobar("[borrada]", campo(clase, plan, "cancelar").toString());
        System.out.println("PlanAlarmas: bien");
    }

    private static Set<String> conjunto(String... v) {
        return new HashSet<>(Arrays.asList(v));
    }

    private static Object campo(Class<?> clase, Object o, String nombre) throws Exception {
        Field f = clase.getDeclaredField(nombre);
        f.setAccessible(true);
        return f.get(o);
    }

    private static void comprobar(String quiero, String hay) {
        if (!quiero.equals(hay)) throw new AssertionError("quería " + quiero + " y hay " + hay);
    }
}
