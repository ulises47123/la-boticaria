package ar.laboticaria.nativa;

import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Set;

/** Lógica pura de las alarmas (sin Android): qué programar y qué cancelar. La prueba tools/pruebas. */
final class PlanAlarmas {
    /** Una alarma vencida hace menos que esto todavía suena (el teléfono se estaba prendiendo, por ejemplo). */
    static final long GRACIA_MS = 5 * 60 * 1000L;

    final Map<String, Long> programar = new LinkedHashMap<>();
    final Set<String> cancelar = new HashSet<>();

    /**
     * @param archivo     id → instante de cada alarma de alarmas.json
     * @param programadas ids que se programaron la vez anterior
     * @param sonadas     ids que ya sonaron
     */
    static PlanAlarmas armar(Map<String, Long> archivo, Set<String> programadas, Set<String> sonadas, long ahora) {
        PlanAlarmas plan = new PlanAlarmas();
        for (Map.Entry<String, Long> a : archivo.entrySet()) {
            if (a.getValue() > ahora - GRACIA_MS && !sonadas.contains(a.getKey())) {
                plan.programar.put(a.getKey(), a.getValue());
            }
        }
        plan.cancelar.addAll(programadas);
        plan.cancelar.removeAll(plan.programar.keySet());
        return plan;
    }
}
