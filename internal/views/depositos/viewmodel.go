package depositos

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	sqlc "trackinv.com/db/sqlc"
	accviews "trackinv.com/internal/views/acciones"
)

type DepositoRow struct {
	ID         int32
	MesLabel   string
	Tipo       string
	IsRetiro   bool
	ARSFmt     string
	USDFmt     string
}

type PageData struct {
	UserName     string
	UserEmail    string
	CurrentMonth string
	USDRate      float64
	USDRateFmt   string
	FechaDesde   string
	FechaHasta   string
	FlashError   string
	FlashSuccess string
	TotalCount   int64
	NetoARSFmt   string
	NetoUSDFmt   string
	Page         int
	TotalPages   int
	Rows         []DepositoRow
}

var mesesLargo = []string{
	"", "Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
	"Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre",
}

func FormatMonthLabel(t time.Time) string {
	return fmt.Sprintf("%s %d", mesesLargo[int(t.Month())], t.Year())
}

func BuildPageData(
	userName, userEmail string,
	usdRate float64,
	fechaDesde, fechaHasta string,
	flashErr, flashOk string,
	totales sqlc.GetDepositosTotalesRow,
	rows []sqlc.FilterDepositosRow,
	page, pageSize int,
	now time.Time,
) PageData {
	totARS, _ := strconv.ParseFloat(strings.TrimSpace(totales.TotalArs), 64)
	totUSD, _ := strconv.ParseFloat(strings.TrimSpace(totales.TotalUsd), 64)

	var filteredTotal int64
	if len(rows) > 0 {
		filteredTotal = rows[0].TotalCount
	}
	totalPages := 1
	if filteredTotal > 0 {
		totalPages = int((filteredTotal + int64(pageSize) - 1) / int64(pageSize))
	}

	viewRows := make([]DepositoRow, 0, len(rows))
	for _, r := range rows {
		ars, _ := strconv.ParseFloat(strings.TrimSpace(r.MontoArs), 64)
		usd, _ := strconv.ParseFloat(strings.TrimSpace(r.MontoUsd), 64)
		isRetiro := ars < 0 || usd < 0
		tipo := "Depósito"
		if isRetiro {
			tipo = "Extracción"
		}
		viewRows = append(viewRows, DepositoRow{
			ID:       r.ID,
			MesLabel: FormatMonthLabel(r.Fecha),
			Tipo:     tipo,
			IsRetiro: isRetiro,
			ARSFmt:   accviews.FormatMoney(ars, "ARS"),
			USDFmt:   accviews.FormatMoney(usd, "USD"),
		})
	}

	return PageData{
		UserName:     userName,
		UserEmail:    userEmail,
		CurrentMonth: now.Format("2006-01"),
		USDRate:      usdRate,
		USDRateFmt:   accviews.FormatNumberAR(usdRate, 0, false),
		FechaDesde:   fechaDesde,
		FechaHasta:   fechaHasta,
		FlashError:   flashErr,
		FlashSuccess: flashOk,
		TotalCount:   totales.TotalCount,
		NetoARSFmt:   accviews.FormatMoney(totARS, "ARS"),
		NetoUSDFmt:   accviews.FormatMoney(totUSD, "USD"),
		Page:         page,
		TotalPages:   totalPages,
		Rows:         viewRows,
	}
}

func (d PageData) QueryURL(page int) string {
	q := url.Values{}
	if d.FechaDesde != "" {
		q.Set("fecha_desde", d.FechaDesde)
	}
	if d.FechaHasta != "" {
		q.Set("fecha_hasta", d.FechaHasta)
	}
	if page > 1 {
		q.Set("page", strconv.Itoa(page))
	}
	enc := q.Encode()
	if enc == "" {
		return "/depositos"
	}
	return "/depositos?" + enc
}
