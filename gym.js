// ===== 5 CLASES ABSTRACTAS =====
class Persona {
    constructor(nombre, edad) {
        if (this.constructor === Persona) {
            throw new Error("No se puede instanciar una clase abstracta");
        }
        if (!nombre || nombre.trim() === "") throw new Error("Nombre inválido");
        if (edad < 0) throw new Error("Edad inválida");
        this.nombre = nombre;
        this.edad = edad;
    }
    
    mostrarInfo() {
        throw new Error("Método abstracto no implementado");
    }
    
    getNombre() { return this.nombre; }
    getEdad() { return this.edad; }
}

class Cliente extends Persona {
    constructor(nombre, edad, objetivo) {
        super(nombre, edad);
        if (this.constructor === Cliente) {
            throw new Error("No se puede instanciar una clase abstracta");
        }
        this.objetivo = objetivo;
    }
    
    seguirRutina() {
        throw new Error("Método abstracto no implementado");
    }
}

class Entrenador extends Persona {
    constructor(nombre, edad, experiencia) {
        super(nombre, edad);
        if (this.constructor === Entrenador) {
            throw new Error("No se puede instanciar una clase abstracta");
        }
        this.experiencia = experiencia;
    }
    
    planificarRutina() {
        throw new Error("Método abstracto no implementado");
    }
}

class Ejercicio {
    constructor(nombre, series) {
        if (this.constructor === Ejercicio) {
            throw new Error("No se puede instanciar una clase abstracta");
        }
        this.nombre = nombre;
        this.series = series;
    }
    
    ejecutar() {
        throw new Error("Método abstracto no implementado");
    }
}

class MaquinaGym {
    constructor(tipo) {
        if (this.constructor === MaquinaGym) {
            throw new Error("No se puede instanciar una clase abstracta");
        }
        this.tipo = tipo;
        this.disponible = true;
    }
    
    usar() {
        throw new Error("Método abstracto no implementado");
    }
}

// ===== 5 INTERFACES (Simuladas con métodos obligatorios) =====
class IPersona {
    hablar() {
        throw new Error("Método de interfaz no implementado");
    }
}

class ICliente {
    registrarProgreso() {
        throw new Error("Método de interfaz no implementado");
    }
}

class IEntrenador {
    corregirPostura() {
        throw new Error("Método de interfaz no implementado");
    }
}

class IEjercicio {
    agregarSeries(s) {
        throw new Error("Método de interfaz no implementado");
    }
}

class IMaquina {
    mantenimiento() {
        throw new Error("Método de interfaz no implementado");
    }
}

