package main

import (
    "fmt"
)

// ===== 5 CLASES ABSTRACTAS (Interfaces en Go) =====
type Persona interface {
    MostrarInfo()
    GetNombre() string
    GetEdad() int
}

type PersonaBase struct {
    nombre string
    edad   int
}

func NewPersonaBase(nombre string, edad int) *PersonaBase {
    if nombre == "" {
        panic("Nombre inválido")
    }
    if edad < 0 {
        panic("Edad inválida")
    }
    return &PersonaBase{nombre: nombre, edad: edad}
}

func (p *PersonaBase) GetNombre() string { return p.nombre }
func (p *PersonaBase) GetEdad() int      { return p.edad }

type Cliente interface {
    Persona
    SeguirRutina()
}

type ClienteBase struct {
    *PersonaBase
    objetivo string
}

func NewClienteBase(nombre string, edad int, objetivo string) *ClienteBase {
    return &ClienteBase{
        PersonaBase: NewPersonaBase(nombre, edad),
        objetivo:    objetivo,
    }
}

type Entrenador interface {
    Persona
    PlanificarRutina()
}

type EntrenadorBase struct {
    *PersonaBase
    experiencia int
}

func NewEntrenadorBase(nombre string, edad int, experiencia int) *EntrenadorBase {
    return &EntrenadorBase{
        PersonaBase: NewPersonaBase(nombre, edad),
        experiencia: experiencia,
    }
}

type Ejercicio interface {
    Ejecutar()
    AgregarSeries(s int)
}

type EjercicioBase struct {
    nombre string
    series int
}

func NewEjercicioBase(nombre string, series int) *EjercicioBase {
    return &EjercicioBase{nombre: nombre, series: series}
}

type MaquinaGym interface {
    Usar()
    Mantenimiento()
}

type MaquinaGymBase struct {
    tipo       string
    disponible bool
}

func NewMaquinaGymBase(tipo string) *MaquinaGymBase {
    return &MaquinaGymBase{tipo: tipo, disponible: true}
}

// ===== 5 INTERFACES =====
type IPersona interface {
    Hablar()
}

type ICliente interface {
    RegistrarProgreso()
}

type IEntrenador interface {
    CorregirPostura()
}

type IEjercicio interface {
    AgregarSeries(s int)
}

type IMaquina interface {
    Mantenimiento()
}

// ===== 5 MÉTODOS VIRTUALES (ESTRUCTURAS CON IMPLEMENTACIÓN) =====
type ClienteRegular struct {
    *ClienteBase
}

func NewClienteRegular(nombre string, edad int, objetivo string) *ClienteRegular {
    return &ClienteRegular{
        ClienteBase: NewClienteBase(nombre, edad, objetivo),
    }
}

func (c *ClienteRegular) MostrarInfo() {
    fmt.Printf("Cliente: %s, Edad: %d, Objetivo: %s\n", c.GetNombre(), c.GetEdad(), c.objetivo)
}

func (c *ClienteRegular) SeguirRutina() {
    fmt.Printf("%s está siguiendo rutina...\n", c.GetNombre())
}

func (c *ClienteRegular) Hablar() {
    fmt.Printf("¡Hola! Soy %s\n", c.GetNombre())
}

func (c *ClienteRegular) RegistrarProgreso() {
    fmt.Printf("Progreso de %s registrado exitosamente\n", c.GetNombre())
}

type ClientePremium struct {
    *ClienteBase
    nutricionista bool
}

func NewClientePremium(nombre string, edad int, objetivo string, nutricionista bool) *ClientePremium {
    return &ClientePremium{
        ClienteBase:   NewClienteBase(nombre, edad, objetivo),
        nutricionista: nutricionista,
    }
}

func (c *ClientePremium) MostrarInfo() {
    fmt.Printf("ClientePremium: %s, Nutricionista: %v\n", c.GetNombre(), c.nutricionista)
}

func (c *ClientePremium) SeguirRutina() {
    fmt.Printf("%s sigue rutina premium con entrenador personal\n", c.GetNombre())
}

func (c *ClientePremium) Hablar() {
    fmt.Println("¡Hola soy cliente premium!")
}

func (c *ClientePremium) RegistrarProgreso() {
    fmt.Printf("Progreso premium de %s registrado\n", c.GetNombre())
}

type EntrenadorProfesional struct {
    *EntrenadorBase
}

func NewEntrenadorProfesional(nombre string, edad int, experiencia int) *EntrenadorProfesional {
    return &EntrenadorProfesional{
        EntrenadorBase: NewEntrenadorBase(nombre, edad, experiencia),
    }
}

func (e *EntrenadorProfesional) MostrarInfo() {
    fmt.Printf("Entrenador: %s, Experiencia: %d años\n", e.GetNombre(), e.experiencia)
}

func (e *EntrenadorProfesional) PlanificarRutina() {
    fmt.Printf("%s planificó una rutina personalizada\n", e.GetNombre())
}

func (e *EntrenadorProfesional) Hablar() {
    fmt.Println("¡Vamos a entrenar!")
}

func (e *EntrenadorProfesional) CorregirPostura() {
    fmt.Printf("%s corrigió tu postura\n", e.GetNombre())
}

type EjercicioBasico struct {
    *EjercicioBase
}

func NewEjercicioBasico(nombre string, series int) *EjercicioBasico {
    return &EjercicioBasico{
        EjercicioBase: NewEjercicioBase(nombre, series),
    }
}

func (e *EjercicioBasico) Ejecutar() {
    fmt.Printf("Ejecutando: %s con %d series\n", e.nombre, e.series)
}

func (e *EjercicioBasico) AgregarSeries(s int) {
    e.series += s
    fmt.Printf("Series actualizadas a: %d\n", e.series)
}

type MaquinaCardio struct {
    *MaquinaGymBase
}

func NewMaquinaCardio(tipo string) *MaquinaCardio {
    return &MaquinaCardio{
        MaquinaGymBase: NewMaquinaGymBase(tipo),
    }
}

func (m *MaquinaCardio) Usar() {
    if m.disponible {
        fmt.Printf("Usando máquina: %s\n", m.tipo)
    } else {
        fmt.Println("Máquina no disponible")
    }
}

func (m *MaquinaCardio) Mantenimiento() {
    fmt.Printf("Mantenimiento de %s realizado\n", m.tipo)
    m.disponible = false
}

// ===== MÉTODO PRINCIPAL =====
func main() {
    fmt.Println("===== CLIENTES =====")
    cliente1 := NewClienteRegular("Juan", 25, "Ganar masa")
    cliente1.MostrarInfo()
    cliente1.Hablar()
    cliente1.SeguirRutina()
    cliente1.RegistrarProgreso()

    fmt.Println("\n")
    cliente2 := NewClientePremium("María", 30, "Perder peso", true)
    cliente2.MostrarInfo()
    cliente2.Hablar()
    cliente2.SeguirRutina()
    cliente2.RegistrarProgreso()

    fmt.Println("\n===== ENTRENADOR =====")
    entrenador := NewEntrenadorProfesional("Carlos", 35, 10)
    entrenador.MostrarInfo()
    entrenador.Hablar()
    entrenador.PlanificarRutina()
    entrenador.CorregirPostura()

    fmt.Println("\n===== EJERCICIO =====")
    ejercicio := NewEjercicioBasico("Flexiones", 3)
    ejercicio.Ejecutar()
    ejercicio.AgregarSeries(2)

    fmt.Println("\n===== MÁQUINA =====")
    maquina := NewMaquinaCardio("Cinta de correr")
    maquina.Usar()
    maquina.Mantenimiento()
}