# Concurrent Image Processing Pipeline

## Descripción

Este proyecto implementa un pipeline de procesamiento de imágenes concurrente utilizando Go y EbitenEngine. El sistema demuestra el patrón de concurrencia Pipeline aplicado al procesamiento de imágenes:

- **Goroutines**: Cada etapa del pipeline se ejecuta en goroutines independientes
- **Canales**: Comunicación entre etapas mediante canales
- **Sincronización**: Uso de `sync.Mutex` para proteger datos compartidos
- **Patrón Pipeline**: Procesamiento secuencial concurrente (Original → Escala de grises → Desenfoque → Detección de bordes)

## Características

- Generación automática de imágenes aleatorias (8 imágenes por ejecución)
- Pipeline de procesamiento de 4 etapas concurrentes
- Visualización en tiempo real del progreso
- Interfaz gráfica con EbitenEngine que muestra el estado de las imágenes
- Indicadores visuales de imágenes procesadas vs no procesadas
- Terminación automática cuando todas las imágenes están procesadas

## Requisitos

- Go 1.20+
- Ebiten v2

## Instalación

```bash
go mod tidy
```

## Ejecución

```bash
go run cmd/main.go
```

El programa procesará automáticamente 8 imágenes y terminará cuando todas estén completamente procesadas.

Para detectar condiciones de carrera:

```bash
go run -race main.go
```

## Arquitectura

### Componentes principales

1. **pkg/image**: Paquete para manejo de imágenes
   - `ImageData`: Estructura que representa cada imagen con ID, datos de imagen, posición y estado de procesamiento
   - `GenerateRandomImage`: Genera imágenes aleatorias
   - `ConvertToGrayscale`, `ApplyBlur`, `ApplyEdgeDetection`: Funciones de procesamiento de imágenes

2. **pkg/pipeline**: Paquete para el pipeline de procesamiento
   - `ImagePipeline`: Coordina el pipeline concurrente
   - `imageProducer`, `grayScaleWorker`, `blurWorker`, `edgeDetectionWorker`: Workers del pipeline
   - Canales para comunicación entre etapas

3. **pkg/ui**: Paquete para la interfaz gráfica
   - `ImageProcessingUI`: Implementa la interfaz de Ebiten
   - Maneja la visualización y actualización de la UI

4. **cmd/main.go**: Punto de entrada principal

### Pipeline de Procesamiento

1. **Productor** (`imageProducer`):
    - Genera nuevas imágenes aleatorias cada 0.5 segundos
    - Envía imágenes al canal `originalChan`

2. **Escala de Grises** (`grayScaleWorker`):
    - Convierte imágenes a escala de grises (200ms)
    - Envía resultados al canal `grayChan`

3. **Desenfoque** (`blurWorker`):
    - Aplica efecto de desenfoque (200ms)
    - Envía resultados al canal `blurChan`

4. **Detección de Bordes** (`edgeDetectionWorker`):
    - Aplica algoritmo Sobel para detección de bordes (500ms)
    - Marca imágenes como procesadas
    - Envía resultados al canal `edgeChan`

### Flujo de Datos

```
[Productor] → [Escala de Grises] → [Desenfoque] → [Detección de Bordes] → [Visualización]
```

## Patrones de Concurrencia

### Pipeline

```go
// Productor
go app.imageProducer()

// Workers del pipeline
go app.grayScaleWorker()
go app.blurWorker()
go app.edgeDetectionWorker()

// Canales de comunicación
originalChan := make(chan *ImageData, 10)
grayChan     := make(chan *ImageData, 10)
blurChan     := make(chan *ImageData, 10)
edgeChan     := make(chan *ImageData, 10)
```

### Comunicación mediante Canales

```go
// Envío entre etapas
a.originalChan <- imageData
a.grayChan <- imgData
a.blurChan <- imgData
a.edgeChan <- imgData

// Recepción entre etapas
for imgData := range a.originalChan { ... }
for imgData := range a.grayChan { ... }
```

### Sincronización con Mutex

```go
// Protección de datos compartidos
imgData.mu.Lock()
// ... operaciones seguras ...
imgData.mu.Unlock()

a.processedMutex.Lock()
// ... operaciones seguras ...
a.processedMutex.Unlock()
```

## Seguridad y Prevención de Condiciones de Carrera

- Todos los accesos a datos compartidos están protegidos con `sync.Mutex`
- Los canales se utilizan para comunicación segura entre goroutines
- Cada etapa del pipeline procesa imágenes de forma independiente
- Se evitan operaciones bloqueantes en los métodos `Update()` y `Draw()` de Ebiten

## Mejoras Implementadas

1. ✅ Terminación automática del programa cuando todas las imágenes están procesadas
2. ✅ Procesamiento más rápido con tiempos optimizados
3. ✅ Límite de imágenes procesadas por ejecución

## Posibles Mejoras Futuras

1. Añadir más efectos de procesamiento (rotación, ajuste de brillo, etc.)
2. Implementar carga de imágenes reales desde archivos
3. Añadir controles para ajustar parámetros de procesamiento
4. Implementar guardado de imágenes procesadas
5. Mejorar la interfaz gráfica con miniaturas de imágenes

## Documentación Técnica

El código está documentado con comentarios que explican:
- La estructura de datos principal
- El flujo del pipeline concurrente
- Los mecanismos de sincronización
- Los algoritmos de procesamiento de imágenes

## Capturas

[Incluir capturas de pantalla de la aplicación en ejecución mostrando el pipeline]

## Video Demostración

[Incluir enlace a video mostrando el procesamiento en tiempo real]

## Licencia

MIT