package main

import (
	"CON200vsCON210/helpers"
	"CON200vsCON210/output"
	"context"
	"fmt"
	"runtime"
)

func init() {
	// 1. Obtener el número de núcleos lógicos del CPU.
	numCPU := runtime.NumCPU()

	// 2. Establecer GOMAXPROCS al número de núcleos.
	// Esto maximiza la capacidad de tu CPU para ejecutar código Go en paralelo.
	runtime.GOMAXPROCS(numCPU)

	fmt.Printf("CPU Cores Detectados: %d\n", numCPU)
	fmt.Printf("GOMAXPROCS establecido a: %d\n", runtime.GOMAXPROCS(6))
	// runtime.GOMAXPROCS(0) devuelve el valor actual
}
func main() {
	// Leer detalles CON210
	detallesCON210, err := helpers.LeerCONDetalle("CON210169250829.TXT")
	if err != nil {
		fmt.Println("Error leyendo detalles CON210:", err)
		return
	}

	// Leer detalles CON200
	detallesCON200, err := helpers.LeerCON200("CON200169250829.txt")
	if err != nil {
		fmt.Println("Error leyendo CON200169250829.txt:", err)
		return
	}

	// Comparar
	encontrados, matchesCON200, noEncontradosCON210, noEncontradosCON200, err := helpers.CompareCON200vsCON210Concurrent(context.Background(), detallesCON210, detallesCON200)
	if err != nil {
		fmt.Println("Error en la comparación concurrente:", err)
		return
	}

	// Exportar a Excel
	err = output.ExportarComparacionExcel(encontrados, matchesCON200, noEncontradosCON210, noEncontradosCON200, "resultado_comparacion.xlsx")
	if err != nil {
		fmt.Println("Error exportando a Excel:", err)
		return
	}
	fmt.Println("Comparación exportada a resultado_comparacion.xlsx")

}
