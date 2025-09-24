package request

type DetallesCON200 struct {
	IDRed           string
	IDBanco         string
	Numtarj         string
	AccTrans        string
	IndicadorACQ    string
	MtoTrans        string
	TipoTrans       string
	FechaNegocio    string
	FechaTrans      string
	HoraTrans       string
	IdReceptor      string
	IdPagador       string
	IDTrans         string
	IDTerminal      string
	Referencia      string
	FechaTerminal   string
	HoraTerminal    string
	NumCuenta       string
	StatusException string
	TipoAjuste      string
	TipoException   string
	MtoAjuste       string
	IDMoneda        string
	UbiTerminal     string
	CodRespuesta    string
	NumAuth         string
	Disponible      string
}

/*
	FechaTrans
	HoraTrans
	Referencia
	IdReceptor
	TelfDestino -> NumTarj[5:]
	IdPagador
	TelfOrigen -> NumTarj[5:]
	MtoTrans
	StatusException
	TipoException



*/
