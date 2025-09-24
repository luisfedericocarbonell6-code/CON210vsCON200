package helpers

import (
	"bufio"
	"os"
	"strings"

	"CON200vsCON210/request"
)

// Lee y parsea el archivo CON210
func LeerCONDetalle(path string) ([]request.DetalleCON, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var detalles []request.DetalleCON
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		linea := scanner.Text()
		if strings.HasPrefix(linea, "EXTD") && len(linea) >= 143 {
			var tipoD request.DetalleCON
			tipoD.TipoArch = strings.TrimSpace(linea[0:3])
			tipoD.TipoReg = strings.TrimSpace(linea[3:4])
			tipoD.Secuencia = strings.TrimSpace(linea[4:11])
			tipoD.Numtarj = strings.TrimSpace(linea[11:31])
			tipoD.Serial = strings.TrimSpace(linea[31:43])
			tipoD.VFecTrans = strings.TrimSpace(linea[43:49])
			tipoD.CodTerm = strings.TrimSpace(linea[49:57])
			tipoD.Horatran = strings.TrimSpace(linea[57:63])
			tipoD.RefSw7B = strings.TrimSpace(linea[63:75])
			tipoD.CodTrans = strings.TrimSpace(linea[75:77])
			tipoD.Abaaut = strings.TrimSpace(linea[77:81])
			tipoD.Abadisp = strings.TrimSpace(linea[81:85])
			tipoD.TipoCta = strings.TrimSpace(linea[85:87])
			tipoD.TipoCtaOrig = strings.TrimSpace(linea[87:89])
			tipoD.NroCtaOrig = strings.TrimSpace(linea[89:109])
			tipoD.TipoCtaDest = strings.TrimSpace(linea[109:111])
			tipoD.NroCtaDest = strings.TrimSpace(linea[111:131])
			tipoD.Mtosol = strings.TrimSpace(linea[131:143])
			tipoD.Mtodisp1 = strings.TrimSpace(linea[143:155])
			tipoD.Secuencia2 = strings.TrimSpace(linea[155:158])
			tipoD.Resp = strings.TrimSpace(linea[158:161])
			tipoD.Canal = strings.TrimSpace(linea[161:164])
			if len(linea) >= 179 {
				tipoD.Resphisto = strings.TrimSpace(linea[176:179])
			}
			if len(linea) > 167 {
				tipoD.ActionEmi1 = strings.TrimSpace(linea[164:167])
				tipoD.RespConEmi1 = strings.TrimSpace(linea[167:170])
				tipoD.ActionEmi2 = strings.TrimSpace(linea[170:173])
				tipoD.RespConEmi2 = strings.TrimSpace(linea[173:176])
			}
			detalles = append(detalles, tipoD)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return detalles, nil
}

func LeerCON200(path string) ([]request.DetallesCON200, error) {

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var detalles []request.DetallesCON200
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		linea := scanner.Text()
		if len(linea) < 120 { // Ajusta el mínimo según el largo esperado
			continue
		}
		var D200 request.DetallesCON200
		D200.IDRed = strings.TrimSpace(linea[0:4])               // 1-4
		D200.IDBanco = strings.TrimSpace(linea[4:8])             // 5-8
		D200.Numtarj = strings.TrimSpace(linea[8:27])            // 9-27 (19)
		D200.AccTrans = strings.TrimSpace(linea[27:30])          // 28-30 (3)
		D200.IndicadorACQ = strings.TrimSpace(linea[30:31])      // 31-36 (6)
		D200.MtoTrans = strings.TrimSpace(linea[31:46])          // 37-47 (11)
		D200.TipoTrans = strings.TrimSpace(linea[46:48])         // 48-49 (2)
		D200.FechaNegocio = strings.TrimSpace(linea[48:54])      // 50-55 (6)
		D200.FechaTrans = strings.TrimSpace(linea[54:60])        // 56-61 (6)
		D200.HoraTrans = strings.TrimSpace(linea[60:68])         // 62-67 (6)
		D200.IdReceptor = strings.TrimSpace(linea[68:79])        // 68-78 (11)
		D200.IdPagador = strings.TrimSpace(linea[79:90])         // 79-89 (11)
		D200.IDTrans = strings.TrimSpace(linea[90:96])           // 90-97 (8)
		D200.IDTerminal = strings.TrimSpace(linea[96:111])       // 98-112 (15)
		D200.Referencia = strings.TrimSpace(linea[111:123])      // 113-124 (12)
		D200.FechaTerminal = strings.TrimSpace(linea[123:129])   // 125-130 (6)
		D200.HoraTerminal = strings.TrimSpace(linea[129:137])    // 131-138 (8)
		D200.NumCuenta = strings.TrimSpace(linea[137:165])       // 139-166 (28)
		D200.StatusException = strings.TrimSpace(linea[165:168]) // 167-169 (3)
		D200.TipoAjuste = strings.TrimSpace(linea[168:169])      // 170 (1)
		D200.TipoException = strings.TrimSpace(linea[169:170])   // 171 (1)
		D200.MtoAjuste = strings.TrimSpace(linea[170:185])       // 172-186 (15)
		D200.IDMoneda = strings.TrimSpace(linea[185:188])        // 187-189 (3)
		D200.UbiTerminal = strings.TrimSpace(linea[188:228])     // 190-229 (40)
		D200.CodRespuesta = strings.TrimSpace(linea[228:230])    // 230-231 (2)
		D200.NumAuth = strings.TrimSpace(linea[230:236])         // 232-237 (6)
		/* D200.Disponible = strings.TrimSpace(linea[236:269])      // 238-271 (34) */
		detalles = append(detalles, D200)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return detalles, nil
}
