package output

import (
	"CON200vsCON210/request"
	"fmt"

	"github.com/xuri/excelize/v2"
)

// Exporta los resultados de la comparación a un archivo Excel con 3 hojas
// Para mostrar Estado200 (CodRespuesta de CON200) en la hoja de Encontrados,
// se debe pasar el slice de matches de CON200 en el mismo orden que encontrados.
func ExportarComparacionExcel(
	encontrados []request.DetalleCON,
	matchesCON200 []request.DetallesCON200,
	noEncontradosCON210 []request.DetalleCON,
	noEncontradosCON200 []request.DetallesCON200,
	outputPath string,
) error {
	f := excelize.NewFile()

	// Hoja 1: Encontrados
	f.NewSheet("Encontrados")
	if idx, err := f.GetSheetIndex("Encontrados"); err == nil {
		f.SetActiveSheet(idx)
	}
	f.SetSheetRow("Encontrados", "A1", &[]interface{}{
		"Fecha", "Hora", "Referencia", "BancoDestino", "TelfDestino", "BancoOrigen", "TelfOrigen", "Monto", "Estado210", "Tipo", "Estado200"})
	for i, d := range encontrados {
		var codRespuesta200 string
		if i < len(matchesCON200) {
			codRespuesta200 = matchesCON200[i].CodRespuesta
		}
		mtosolFormatted := 0.0
		if len(d.Mtosol) > 0 {
			// Quitar ceros a la izquierda y convertir a float
			var montoStr = d.Mtosol
			for len(montoStr) > 1 && montoStr[0] == '0' {
				montoStr = montoStr[1:]
			}
			if len(montoStr) > 2 {
				fmt.Sscanf(montoStr[:len(montoStr)-2]+"."+montoStr[len(montoStr)-2:], "%f", &mtosolFormatted)
			} else {
				fmt.Sscanf(montoStr, "%f", &mtosolFormatted)
			}
		}
		fecha := ""
		if len(d.VFecTrans) == 6 {
			fecha = fmt.Sprintf("20%s-%s-%s", d.VFecTrans[0:2], d.VFecTrans[2:4], d.VFecTrans[4:6])
		}
		hora := ""
		if len(d.Horatran) == 6 {
			hora = fmt.Sprintf("%s:%s:%s", d.Horatran[0:2], d.Horatran[2:4], d.Horatran[4:6])
		}
		bancoDestino := d.Abadisp
		telfDestino := ""
		if len(d.NroCtaDest) >= 6 {
			telfDestino = fmt.Sprintf("0%s", d.NroCtaDest[5:])
		}
		bancoOrigen := ""
		if len(d.Numtarj) >= 6 {
			bancoOrigen = d.Numtarj[2:6]
		}
		telfOrigen := ""
		if len(d.NroCtaOrig) >= 6 {
			telfOrigen = fmt.Sprintf("0%s", d.NroCtaOrig[5:])
		}
		estado := ""
		if len(d.Secuencia2) > 1 {
			estado = d.Secuencia2[1:]
		}
		f.SetSheetRow("Encontrados", fmt.Sprintf("A%d", i+2), &[]interface{}{
			fecha,
			hora,
			d.RefSw7B,
			bancoDestino,
			telfDestino,
			bancoOrigen,
			telfOrigen,
			mtosolFormatted,
			estado,
			d.Canal,
			codRespuesta200,
		})
	}

	// Hoja 2: No encontrados CON210
	f.NewSheet("No encontrados CON210")
	f.SetSheetRow("No encontrados CON210", "A1", &[]interface{}{
		"Fecha", "Hora", "Referencia", "BancoDestino", "TelfDestino", "BancoOrigen", "TelfOrigen", "Monto", "Estado", "Tipo", "Estado2"})
	for i, d := range noEncontradosCON210 {
		mtosolFormatted := 0.0
		if len(d.Mtosol) > 0 {
			var montoStr = d.Mtosol
			for len(montoStr) > 1 && montoStr[0] == '0' {
				montoStr = montoStr[1:]
			}
			if len(montoStr) > 2 {
				fmt.Sscanf(montoStr[:len(montoStr)-2]+"."+montoStr[len(montoStr)-2:], "%f", &mtosolFormatted)
			} else {
				fmt.Sscanf(montoStr, "%f", &mtosolFormatted)
			}
		}
		fecha := ""
		if len(d.VFecTrans) == 6 {
			fecha = fmt.Sprintf("20%s-%s-%s", d.VFecTrans[0:2], d.VFecTrans[2:4], d.VFecTrans[4:6])
		}
		hora := ""
		if len(d.Horatran) == 6 {
			hora = fmt.Sprintf("%s:%s:%s", d.Horatran[0:2], d.Horatran[2:4], d.Horatran[4:6])
		}
		bancoDestino := d.Abadisp
		telfDestino := ""
		if len(d.NroCtaDest) >= 6 {
			telfDestino = fmt.Sprintf("0%s", d.NroCtaDest[5:])
		}
		bancoOrigen := ""
		if len(d.Numtarj) >= 6 {
			bancoOrigen = d.Numtarj[2:6]
		}
		telfOrigen := ""
		if len(d.NroCtaOrig) >= 6 {
			telfOrigen = fmt.Sprintf("0%s", d.NroCtaOrig[5:])
		}
		estado := ""
		if len(d.Secuencia2) > 1 {
			estado = d.Secuencia2[1:]
		}
		f.SetSheetRow("No encontrados CON210", fmt.Sprintf("A%d", i+2), &[]interface{}{
			fecha,
			hora,
			d.RefSw7B,
			bancoDestino,
			telfDestino,
			bancoOrigen,
			telfOrigen,
			mtosolFormatted,
			estado,
			d.Canal,
		})
	}

	// Hoja 3: No encontrados CON200
	f.NewSheet("No encontrados CON200")
	f.SetSheetRow("No encontrados CON200", "A1", &[]interface{}{"Fecha", "Hora", "Referencia", "BancoDestino", "TelfDestino", "BancoOrigen", "TelfOrigen", "Monto", "Estado"})
	for i, d := range noEncontradosCON200 {
		mtoTransFormatted := 0.0
		if len(d.MtoTrans) > 0 {
			var montoStr = d.MtoTrans
			for len(montoStr) > 1 && montoStr[0] == '0' {
				montoStr = montoStr[1:]
			}
			if len(montoStr) > 2 {
				fmt.Sscanf(montoStr[:len(montoStr)-2]+"."+montoStr[len(montoStr)-2:], "%f", &mtoTransFormatted)
			} else {
				fmt.Sscanf(montoStr, "%f", &mtoTransFormatted)
			}
		}
		fecha := d.FechaTrans
		if len(d.FechaTrans) == 6 {
			fecha = fmt.Sprintf("20%s-%s-%s", d.FechaTrans[0:2], d.FechaTrans[2:4], d.FechaTrans[4:6])
		}
		hora := d.HoraTrans
		if len(d.HoraTrans) == 6 {
			hora = fmt.Sprintf("%s:%s:%s", d.HoraTrans[0:2], d.HoraTrans[2:4], d.HoraTrans[4:6])
		}
		f.SetSheetRow("No encontrados CON200", fmt.Sprintf("A%d", i+2), &[]interface{}{
			fecha,
			hora,
			d.Referencia,
			d.IdReceptor[7:],
			d.Numtarj[6:],
			d.IdPagador[7:],
			d.NumCuenta,
			mtoTransFormatted,
			d.CodRespuesta,
			d.TipoException,
		})
	}

	// Elimina la hoja por defecto si existe
	if idx, err := f.GetSheetIndex("Sheet1"); err == nil && idx != -1 {
		f.DeleteSheet("Sheet1")
	}

	return f.SaveAs(outputPath)
}

/*  FechaTrans
HoraTrans
Referencia
IdReceptor
TelfDestino -> NumTarj[5:]
IdPagador
TelfOrigen -> NumCuenta[5:]
MtoTrans
StatusException
TipoException
*/
