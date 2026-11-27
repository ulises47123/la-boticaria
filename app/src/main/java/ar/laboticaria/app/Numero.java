package ar.laboticaria.app;

/**
 * Acomoda el número de WhatsApp como lo escriba la persona: con espacios, guiones, paréntesis,
 * con + o 00 adelante, con el 0 del área o el 15 de los celulares de Argentina, o sin código de país.
 * WhatsApp necesita todo junto y con el código de país; en Argentina además con el 9: 5493881234567.
 */
final class Numero {
    private Numero() {
    }

    /** El número listo para WhatsApp (solo dígitos), o null si no parece un número completo. */
    static String normalizar(String escrito) {
        if (escrito == null) return null;
        String d = escrito.replaceAll("\\D", "");
        if (d.startsWith("00")) d = d.substring(2); // 0054... = +54...

        if (d.startsWith("54")) {
            String resto = d.substring(2);
            if (resto.startsWith("9")) resto = resto.substring(1);
            if (resto.startsWith("0")) resto = resto.substring(1);
            resto = sacar15(resto);
            if (esArgentino(resto)) return "549" + resto;
        } else if (d.startsWith("0")) {
            // 0388 15 412-3456: número argentino escrito como se marca en el país
            String resto = sacar15(d.substring(1));
            if (esArgentino(resto)) return "549" + resto;
        } else {
            // 388 412-3456 o 388 15 412-3456: argentino sin código de país
            String resto = sacar15(d);
            if (esArgentino(resto)) return "549" + resto;
        }
        // Otro país: se usa tal cual vino (ya trae su código)
        return d.length() >= 8 && d.length() <= 15 ? d : null;
    }

    /**
     * Para mostrarle a la persona qué número se va a usar: +54 9 3884123456. El área y el número
     * no se separan porque el largo del área cambia (11, 388, 3854...) y cortarlo mal confunde.
     */
    static String paraMostrar(String n) {
        if (n.startsWith("549") && n.length() == 13) return "+54 9 " + n.substring(3);
        return "+" + n;
    }

    /** Área + número local de Argentina: 10 cifras, y las áreas empiezan con 1, 2 o 3. */
    private static boolean esArgentino(String n) {
        return n.length() == 10 && "123".indexOf(n.charAt(0)) >= 0;
    }

    /** Saca el 15 que va después del código de área (2 a 4 cifras) en los celulares argentinos. */
    private static String sacar15(String n) {
        if (n.length() != 12) return n;
        for (int area = 2; area <= 4; area++) {
            if (n.startsWith("15", area)) return n.substring(0, area) + n.substring(area + 2);
        }
        return n;
    }
}
