package helpers

import (
	"CON200vsCON210/request"
	"context"
	"fmt"
	"strings"
	"sync"

	"golang.org/x/sync/errgroup"
)

const (
	MaxConcurrency = 20000
)

type CompareResult struct {
	Encontrado     *request.DetalleCON
	NoEncontrado   *request.DetalleCON
	IdxCON200Usado int
}

func CompareCON200vsCON210Concurrent(
	ctx context.Context,
	detallesCON210 []request.DetalleCON,
	detallesCON200 []request.DetallesCON200,
) ([]request.DetalleCON, []request.DetallesCON200, []request.DetalleCON, []request.DetallesCON200, error) {
	var (
		muUsados     sync.Mutex
		usadosCON200 = make(map[int]bool)
	)

	encontradosCh := make(chan struct {
		d210 request.DetalleCON
		d200 request.DetallesCON200
	}, len(detallesCON210))
	noEncontradosCh := make(chan *request.DetalleCON, len(detallesCON210))

	parseMonto := func(montoStr string) float64 {
		for len(montoStr) > 1 && montoStr[0] == '0' {
			montoStr = montoStr[1:]
		}
		var monto float64
		if len(montoStr) > 2 {
			fmt.Sscanf(montoStr[:len(montoStr)-2]+"."+montoStr[len(montoStr)-2:], "%f", &monto)
		} else {
			fmt.Sscanf(montoStr, "%f", &monto)
		}
		return monto
	}

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(MaxConcurrency)

	for idx210, d210 := range detallesCON210 {
		idx210, d210 := idx210, d210
		g.Go(func() error {
			ref210 := strings.TrimLeft(strings.TrimSpace(d210.RefSw7B), "0")
			monto210 := parseMonto(d210.Mtosol)
			fmt.Printf("[CON210] idx210=%d Ref=%s Monto=%.2f\n", idx210, ref210, monto210)
			found := false
			var matchD200 request.DetallesCON200
			for idx200, d200 := range detallesCON200 {
				muUsados.Lock()
				used := usadosCON200[idx200]
				muUsados.Unlock()
				if used {
					continue
				}
				ref200 := strings.TrimLeft(strings.TrimSpace(d200.Referencia), "0")
				match := false
				if len(ref210) >= 12 && len(ref200) >= 12 && ref210[len(ref210)-12:] == ref200[len(ref200)-12:] {
					match = true
				} else if len(ref210) >= 9 && len(ref200) >= 9 && ref210[len(ref210)-9:] == ref200[len(ref200)-9:] {
					match = true
				}
				if match {
					monto200 := parseMonto(d200.MtoTrans)
					fmt.Printf("  [MATCH] idx210=%d Ref210=%s idx200=%d Ref200=%s Monto210=%.2f Monto200=%.2f\n", idx210, ref210, idx200, ref200, monto210, monto200)
					if monto210 == monto200 {
						fmt.Printf("    [ENCONTRADO] idx210=%d idx200=%d Ref=%s Monto=%.2f\n", idx210, idx200, ref210, monto210)
						muUsados.Lock()
						usadosCON200[idx200] = true
						muUsados.Unlock()
						matchD200 = d200
						encontradosCh <- struct {
							d210 request.DetalleCON
							d200 request.DetallesCON200
						}{d210: d210, d200: matchD200}
						found = true
						break
					}
				}
			}
			if !found {
				noEncontradosCh <- &d210
				fmt.Printf("  [NO ENCONTRADO] idx210=%d Ref=%s Monto=%.2f\n", idx210, ref210, monto210)
			}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, nil, nil, err
	}
	close(encontradosCh)
	close(noEncontradosCh)

	var encontrados []request.DetalleCON
	var matchesCON200 []request.DetallesCON200
	var noEncontradosCON210 []request.DetalleCON
	for pair := range encontradosCh {
		encontrados = append(encontrados, pair.d210)
		matchesCON200 = append(matchesCON200, pair.d200)
	}
	for d := range noEncontradosCh {
		noEncontradosCON210 = append(noEncontradosCON210, *d)
	}

	// No encontrados en CON200
	var noEncontradosCON200 []request.DetallesCON200
	for idx, d := range detallesCON200 {
		muUsados.Lock()
		used := usadosCON200[idx]
		muUsados.Unlock()
		if !used {
			noEncontradosCON200 = append(noEncontradosCON200, d)
		}
	}

	return encontrados, matchesCON200, noEncontradosCON210, noEncontradosCON200, nil
}
