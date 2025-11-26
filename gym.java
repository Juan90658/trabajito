//  CLASES ABSTRACTAS 
abstract class Persona {
    private String nombre;
    private int edad;
    
    Persona(String nombre, int edad){
        if (nombre == null || nombre.isEmpty()) throw new IllegalArgumentException("Nombre inválido");
        if (edad < 0) throw new IllegalArgumentException("Edad inválida");
        this.nombre = nombre;
        this.edad = edad;
    }
    
    abstract void mostrarInfo();
    protected String getNombre() { return nombre; }
    protected int getEdad() { return edad; }
}

abstract class Cliente extends Persona {
    protected String objetivo;
    
    Cliente(String n, int e, String o){
        super(n, e);
        this.objetivo = o;
    }
    
    abstract void seguirRutina();
}

abstract class Entrenador extends Persona {
    protected int experiencia;
    
    Entrenador(String n, int e, int ex){
        super(n, e);
        this.experiencia = ex;
    }
    
    abstract void planificarRutina();
}

abstract class Ejercicio {
    protected String nombre;
    protected int series;
    
    Ejercicio(String n, int s){
        this.nombre = n;
        this.series = s;
    }
    
    abstract void ejecutar();
}

abstract class MaquinaGym {
    protected String tipo;
    protected boolean disponible;
    
    MaquinaGym(String t){
        this.tipo = t;
        this.disponible = true;
    }
    
    abstract void usar();
}

//   INTERFACES 
interface IPersona { 
    void hablar(); 
}

interface ICliente { 
    void registrarProgreso();
}

interface IEntrenador { 
    void corregirPostura();
}

interface IEjercicio { 
    void agregarSeries(int s);
}

interface IMaquina { 
    void mantenimiento();
}

// ===== 5 MÉTODOS VIRTUALES 
class ClienteRegular extends Cliente implements IPersona, ICliente {
    ClienteRegular(String n, int e, String o){ super(n, e, o); }
    
    @Override void mostrarInfo(){ 
        System.out.println("Cliente: " + getNombre() + ", Edad: " + getEdad() + ", Objetivo: " + objetivo); 
    }
    
    @Override void seguirRutina(){ 
        System.out.println(getNombre() + " está siguiendo rutina..."); 
    }
    
    @Override public void hablar(){ 
        System.out.println("¡Hola! Soy " + getNombre()); 
    }
    
    @Override public void registrarProgreso(){ 
        System.out.println("Progreso de " + getNombre() + " registrado exitosamente"); 
    }
}

class ClientePremium extends Cliente implements IPersona, ICliente {
    private boolean nutricionista;
    
    ClientePremium(String n, int e, String o, boolean nut){ 
        super(n, e, o); 
        this.nutricionista = nut;
    }
    
    @Override void mostrarInfo(){ 
        System.out.println("ClientePremium: " + getNombre() + ", Nutricionista: " + nutricionista); 
    }
    
    @Override void seguirRutina(){ 
        System.out.println(getNombre() + " sigue rutina premium con entrenador personal"); 
    }
    
    @Override public void hablar(){ 
        System.out.println("¡Hola soy cliente premium!"); 
    }
    
    @Override public void registrarProgreso(){ 
        System.out.println("Progreso premium de " + getNombre() + " registrado"); 
    }
}

class EntrenadorProfesional extends Entrenador implements IPersona, IEntrenador {
    EntrenadorProfesional(String n, int e, int ex){ super(n, e, ex); }
    
    @Override void mostrarInfo(){ 
        System.out.println("Entrenador: " + getNombre() + ", Experiencia: " + experiencia + " años"); 
    }
    
    @Override void planificarRutina(){ 
        System.out.println(getNombre() + " planificó una rutina personalizada"); 
    }
    
    @Override public void hablar(){ 
        System.out.println("¡Vamos a entrenar!"); 
    }
    
    @Override public void corregirPostura(){ 
        System.out.println(getNombre() + " corrigió tu postura"); 
    }
}

class EjercicioBasico extends Ejercicio implements IEjercicio {
    EjercicioBasico(String n, int s){ super(n, s); }
    
    @Override void ejecutar(){ 
        System.out.println("Ejecutando: " + nombre + " con " + series + " series"); 
    }
    
    @Override public void agregarSeries(int s){ 
        this.series += s;
        System.out.println("Series actualizadas a: " + series);
    }
}

class MaquinaCardio extends MaquinaGym implements IMaquina {
    MaquinaCardio(String t){ super(t); }
    
    @Override void usar(){ 
        if(disponible) System.out.println("Usando máquina: " + tipo);
        else System.out.println("Máquina no disponible");
    }
    
    @Override public void mantenimiento(){ 
        System.out.println("Mantenimiento de " + tipo + " realizado"); 
        disponible = false;
    }
}

// MÉTODO PRINCIPAL 
public class gym {
    public static void main(String[] args) {
        System.out.println("===== CLIENTES =====");
        ClienteRegular cliente1 = new ClienteRegular("Juan", 25, "Ganar masa");
        cliente1.mostrarInfo();
        cliente1.hablar();
        cliente1.seguirRutina();
        cliente1.registrarProgreso();
        
        System.out.println("\n");
        ClientePremium cliente2 = new ClientePremium("María", 30, "Perder peso", true);
        cliente2.mostrarInfo();
        cliente2.hablar();
        cliente2.seguirRutina();
        cliente2.registrarProgreso();
        
        System.out.println("\n===== ENTRENADOR =====");
        EntrenadorProfesional entrenador = new EntrenadorProfesional("Carlos", 35, 10);
        entrenador.mostrarInfo();
        entrenador.hablar();
        entrenador.planificarRutina();
        entrenador.corregirPostura();
        
        System.out.println("\n===== EJERCICIO =====");
        EjercicioBasico ejercicio = new EjercicioBasico("Flexiones", 3);
        ejercicio.ejecutar();
        ejercicio.agregarSeries(2);
        
        System.out.println("\n===== MÁQUINA =====");
        MaquinaCardio maquina = new MaquinaCardio("Cinta de correr");
        maquina.usar();
        maquina.mantenimiento();
    }
}