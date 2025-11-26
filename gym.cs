using System;

// ===== 5 CLASES ABSTRACTAS =====
abstract class Persona {
    private string nombre;
    private int edad;
    
    public Persona(string nombre, int edad) {
        if (string.IsNullOrEmpty(nombre)) throw new ArgumentException("Nombre inválido");
        if (edad < 0) throw new ArgumentException("Edad inválida");
        this.nombre = nombre;
        this.edad = edad;
    }
    
    public abstract void MostrarInfo();
    public string GetNombre() { return nombre; }
    public int GetEdad() { return edad; }
}

abstract class Cliente : Persona {
    protected string objetivo;
    
    public Cliente(string n, int e, string o) : base(n, e) {
        this.objetivo = o;
    }
    
    public abstract void SeguirRutina();
}

abstract class Entrenador : Persona {
    protected int experiencia;
    
    public Entrenador(string n, int e, int ex) : base(n, e) {
        this.experiencia = ex;
    }
    
    public abstract void PlanificarRutina();
}

abstract class Ejercicio {
    protected string nombre;
    protected int series;
    
    public Ejercicio(string n, int s) {
        this.nombre = n;
        this.series = s;
    }
    
    public abstract void Ejecutar();
}

abstract class MaquinaGym {
    protected string tipo;
    protected bool disponible;
    
    public MaquinaGym(string t) {
        this.tipo = t;
        this.disponible = true;
    }
    
    public abstract void Usar();
}

// ===== 5 INTERFACES =====
interface IPersona {
    void Hablar();
}

interface ICliente {
    void RegistrarProgreso();
}

interface IEntrenador {
    void CorregirPostura();
}

interface IEjercicio {
    void AgregarSeries(int s);
}

interface IMaquina {
    void Mantenimiento();
}

// ===== 5 MÉTODOS VIRTUALES (CLASES CON IMPLEMENTACIÓN) =====
class ClienteRegular : Cliente, IPersona, ICliente {
    public ClienteRegular(string n, int e, string o) : base(n, e, o) { }
    
    public override void MostrarInfo() {
        Console.WriteLine($"Cliente: {GetNombre()}, Edad: {GetEdad()}, Objetivo: {objetivo}");
    }
    
    public override void SeguirRutina() {
        Console.WriteLine($"{GetNombre()} está siguiendo rutina...");
    }
    
    public void Hablar() {
        Console.WriteLine($"¡Hola! Soy {GetNombre()}");
    }
    
    public void RegistrarProgreso() {
        Console.WriteLine($"Progreso de {GetNombre()} registrado exitosamente");
    }
}

class ClientePremium : Cliente, IPersona, ICliente {
    private bool nutricionista;
    
    public ClientePremium(string n, int e, string o, bool nut) : base(n, e, o) {
        this.nutricionista = nut;
    }
    
    public override void MostrarInfo() {
        Console.WriteLine($"ClientePremium: {GetNombre()}, Nutricionista: {nutricionista}");
    }
    
    public override void SeguirRutina() {
        Console.WriteLine($"{GetNombre()} sigue rutina premium con entrenador personal");
    }
    
    public void Hablar() {
        Console.WriteLine($"¡Hola soy cliente premium!");
    }
    
    public void RegistrarProgreso() {
        Console.WriteLine($"Progreso premium de {GetNombre()} registrado");
    }
}

class EntrenadorProfesional : Entrenador, IPersona, IEntrenador {
    public EntrenadorProfesional(string n, int e, int ex) : base(n, e, ex) { }
    
    public override void MostrarInfo() {
        Console.WriteLine($"Entrenador: {GetNombre()}, Experiencia: {experiencia} años");
    }
    
    public override void PlanificarRutina() {
        Console.WriteLine($"{GetNombre()} planificó una rutina personalizada");
    }
    
    public void Hablar() {
        Console.WriteLine($"¡Vamos a entrenar!");
    }
    
    public void CorregirPostura() {
        Console.WriteLine($"{GetNombre()} corrigió tu postura");
    }
}

class EjercicioBasico : Ejercicio, IEjercicio {
    public EjercicioBasico(string n, int s) : base(n, s) { }
    
    public override void Ejecutar() {
        Console.WriteLine($"Ejecutando: {nombre} con {series} series");
    }
    
    public void AgregarSeries(int s) {
        this.series += s;
        Console.WriteLine($"Series actualizadas a: {series}");
    }
}

class MaquinaCardio : MaquinaGym, IMaquina {
    public MaquinaCardio(string t) : base(t) { }
    
    public override void Usar() {
        if (disponible) {
            Console.WriteLine($"Usando máquina: {tipo}");
        } else {
            Console.WriteLine($"Máquina no disponible");
        }
    }
    
    public void Mantenimiento() {
        Console.WriteLine($"Mantenimiento de {tipo} realizado");
        disponible = false;
    }
}

// ===== MÉTODO PRINCIPAL =====
class Program {
    static void Main() {
        Console.WriteLine("===== CLIENTES =====");
        ClienteRegular cliente1 = new ClienteRegular("Juan", 25, "Ganar masa");
        cliente1.MostrarInfo();
        cliente1.Hablar();
        cliente1.SeguirRutina();
        cliente1.RegistrarProgreso();
        
        Console.WriteLine("\n");
        ClientePremium cliente2 = new ClientePremium("María", 30, "Perder peso", true);
        cliente2.MostrarInfo();
        cliente2.Hablar();
        cliente2.SeguirRutina();
        cliente2.RegistrarProgreso();
        
        Console.WriteLine("\n===== ENTRENADOR =====");
        EntrenadorProfesional entrenador = new EntrenadorProfesional("Carlos", 35, 10);
        entrenador.MostrarInfo();
        entrenador.Hablar();
        entrenador.PlanificarRutina();
        entrenador.CorregirPostura();
        
        Console.WriteLine("\n===== EJERCICIO =====");
        EjercicioBasico ejercicio = new EjercicioBasico("Flexiones", 3);
        ejercicio.Ejecutar();
        ejercicio.AgregarSeries(2);
        
        Console.WriteLine("\n===== MÁQUINA =====");
        MaquinaCardio maquina = new MaquinaCardio("Cinta de correr");
        maquina.Usar();
        maquina.Mantenimiento();
    }
}