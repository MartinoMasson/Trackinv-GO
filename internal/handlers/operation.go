package handlers

import (
	"database/sql"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	sqlc "trackinv.com/db/sqlc"
	"trackinv.com/internal/auth"
	"trackinv.com/internal/marketdata"
	views "trackinv.com/internal/views/operation"
)

const operationsPageSize = 20

func ListOperationsHandler(queries *sqlc.Queries, provider marketdata.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		q := r.URL.Query()
		filters := views.FilterValues{
			FechaDesde: strings.TrimSpace(q.Get("fecha_desde")),
			FechaHasta: strings.TrimSpace(q.Get("fecha_hasta")),
			Tipo:       strings.TrimSpace(q.Get("tipo")),
			Ticker:     strings.ToUpper(strings.TrimSpace(q.Get("ticker"))),
		}

		if filters.Tipo != "" && filters.Tipo != "Compra" && filters.Tipo != "Venta" {
			filters.Tipo = ""
		}

		page := 1
		if rawPage := strings.TrimSpace(q.Get("page")); rawPage != "" {
			if parsed, err := strconv.Atoi(rawPage); err == nil && parsed > 0 {
				page = parsed
			}
		}

		effectiveProvider := userMarketProvider(r, provider)
		usdRate := 1450.0
		if effectiveProvider != nil {
			if rRate, err := effectiveProvider.GetUSDRate(r.Context()); err == nil && rRate > 0 {
				usdRate = rRate
			}
		}

		now := time.Now()
		form := views.OperationForm{
			Fecha:        now.Format("2006-01-02"),
			Tipo:         "Compra",
			Instrumento:  "Acciones",
			MonedaPrecio: "ARS",
			Cotizacion:   strconv.FormatFloat(usdRate, 'f', 0, 64),
		}

		// Modo edición (?edit=<id>)
		if editRaw := strings.TrimSpace(q.Get("edit")); editRaw != "" {
			if editID, err := strconv.Atoi(editRaw); err == nil && editID > 0 {
				opEdit, err := queries.GetOperationByID(r.Context(), sqlc.GetOperationByIDParams{
					ID:     int32(editID),
					UserID: user.ID,
				})
				if err == nil {
					cotiz := usdRate
					totARS, _ := strconv.ParseFloat(opEdit.TotalArs, 64)
					totUSD, _ := strconv.ParseFloat(opEdit.TotalUsd, 64)
					if totUSD > 0 && totARS > 0 {
						cotiz = totARS / totUSD
					}
					form = views.OperationForm{
						IsEdit:       true,
						ID:           opEdit.ID,
						Fecha:        opEdit.Fecha.Format("2006-01-02"),
						Tipo:         opEdit.Operation,
						Ticker:       opEdit.Ticker,
						Instrumento:  opEdit.Instrumento,
						MonedaPrecio: opEdit.MonedaPrecio,
						Precio:       strings.TrimRight(strings.TrimRight(opEdit.Precio, "0"), "."),
						Cantidad:     strings.TrimRight(strings.TrimRight(opEdit.Cantidad, "0"), "."),
						Cotizacion:   strconv.FormatFloat(cotiz, 'f', 2, 64),
					}
				}
			}
		}

		dbTickers, err := queries.GetTickerSuggestions(r.Context(), user.ID)
		if err != nil {
			slog.Warn("error obteniendo sugerencias de tickers", "user_id", user.ID, "err", err)
		}

		data := views.PageData{
			UserName:      user.Name,
			UserEmail:     user.Email,
			TodayISO:      now.Format("2006-01-02"),
			Form:          form,
			FormError:     strings.TrimSpace(q.Get("error")),
			FormSuccess:   strings.TrimSpace(q.Get("ok")),
			Filters:       filters,
			TickerOptions: buildTickerOptions(dbTickers),
			Page:          page,
			PageSize:      operationsPageSize,
		}

		params, filterErr := buildFilterParams(user.ID, filters, page, operationsPageSize)
		if filterErr != "" {
			data.FilterError = filterErr
			renderOperationsResponse(w, r, data)
			return
		}

		rows, err := queries.FilterOperaciones(r.Context(), params)
		if err != nil {
			slog.Error("error filtrando operaciones", "user_id", user.ID, "err", err)
			http.Error(w, "Error al obtener las operaciones", http.StatusInternalServerError)
			return
		}

		if len(rows) > 0 {
			data.TotalCount = rows[0].TotalCount
		}
		if data.TotalCount > 0 {
			data.TotalPages = int((data.TotalCount + int64(operationsPageSize) - 1) / int64(operationsPageSize))
		}

		opRows := make([]views.OperationRow, 0, len(rows))
		for _, row := range rows {
			opRows = append(opRows, views.OperationRow{
				ID:               row.ID,
				FechaFmt:         views.FormatFecha(row.Fecha),
				Tipo:             row.Operation,
				Ticker:           row.Ticker,
				InstrumentoLabel: views.FormatInstrumento(row.Instrumento),
				PrecioFmt:        views.FormatARDecimal(row.Precio, 2),
				CantidadFmt:      views.FormatARQuantity(row.Cantidad),
				TotalARSFmt:      views.FormatARDecimal(row.TotalArs, 2),
				TotalUSDFmt:      views.FormatARDecimal(row.TotalUsd, 2),
				DiasFmt:          views.FormatDiasTranscurridos(row.Fecha, now),
			})
		}
		data.Operations = opRows

		renderOperationsResponse(w, r, data)
	}
}

func CreateOperationHandler(queries *sqlc.Queries, provider marketdata.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		parsed, errMsg := parseOperationForm(r, userMarketProvider(r, provider))
		if errMsg != "" {
			http.Redirect(w, r, "/operaciones?error="+url.QueryEscape(errMsg), http.StatusSeeOther)
			return
		}

		// Si la operación se carga con la fecha de hoy, conservamos la hora actual para mostrar "justo ahora", "1 min", "1 hs", etc.
		now := time.Now()
		if parsed.Fecha.Format("2006-01-02") == now.Format("2006-01-02") {
			parsed.Fecha = now
		}

		if err := queries.UpsertActivo(r.Context(), sqlc.UpsertActivoParams{
			Ticker:          parsed.Ticker,
			Nombre:          defaultTickerName(parsed.Ticker),
			RatioConversion: "1",
			Instrumento:     parsed.Instrumento,
		}); err != nil {
			slog.Error("error asegurando activo financiero", "ticker", parsed.Ticker, "err", err)
			http.Redirect(w, r, "/operaciones?error="+url.QueryEscape("No se pudo registrar el activo financiero."), http.StatusSeeOther)
			return
		}

		_, err := queries.CreateOperationFull(r.Context(), sqlc.CreateOperationFullParams{
			UserID:       user.ID,
			Ticker:       parsed.Ticker,
			Instrumento:  parsed.Instrumento,
			Operation:    parsed.Operation,
			Precio:       parsed.PrecioStr,
			MonedaPrecio: parsed.MonedaPrecio,
			Cantidad:     parsed.CantidadStr,
			TotalUsd:     parsed.TotalUSDStr,
			TotalArs:     parsed.TotalARSStr,
			Fecha:        parsed.Fecha,
		})
		if err != nil {
			slog.Error("error creando operación", "user_id", user.ID, "err", err)
			http.Redirect(w, r, "/operaciones?error="+url.QueryEscape("No se pudo guardar la operación."), http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/operaciones?ok="+url.QueryEscape("Operación cargada correctamente."), http.StatusSeeOther)
	}
}

func UpdateOperationHandler(queries *sqlc.Queries, provider marketdata.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id <= 0 {
			http.Redirect(w, r, "/operaciones?error="+url.QueryEscape("ID de operación inválido."), http.StatusSeeOther)
			return
		}

		parsed, errMsg := parseOperationForm(r, userMarketProvider(r, provider))
		if errMsg != "" {
			http.Redirect(w, r, fmt.Sprintf("/operaciones?edit=%d&error=%s", id, url.QueryEscape(errMsg)), http.StatusSeeOther)
			return
		}

		if err := queries.UpsertActivo(r.Context(), sqlc.UpsertActivoParams{
			Ticker:          parsed.Ticker,
			Nombre:          defaultTickerName(parsed.Ticker),
			RatioConversion: "1",
			Instrumento:     parsed.Instrumento,
		}); err != nil {
			slog.Error("error asegurando activo financiero en edición", "ticker", parsed.Ticker, "err", err)
			http.Redirect(w, r, fmt.Sprintf("/operaciones?edit=%d&error=%s", id, url.QueryEscape("No se pudo registrar el activo financiero.")), http.StatusSeeOther)
			return
		}

		affected, err := queries.UpdateOperacionFull(r.Context(), sqlc.UpdateOperacionFullParams{
			ID:           int32(id),
			UserID:       user.ID,
			Ticker:       parsed.Ticker,
			Instrumento:  parsed.Instrumento,
			Operation:    parsed.Operation,
			Precio:       parsed.PrecioStr,
			MonedaPrecio: parsed.MonedaPrecio,
			Cantidad:     parsed.CantidadStr,
			TotalUsd:     parsed.TotalUSDStr,
			TotalArs:     parsed.TotalARSStr,
			Fecha:        parsed.Fecha,
		})
		if err != nil || affected == 0 {
			slog.Error("error actualizando operación", "id", id, "user_id", user.ID, "err", err)
			http.Redirect(w, r, "/operaciones?error="+url.QueryEscape("No se pudo actualizar la operación."), http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/operaciones?ok="+url.QueryEscape("Operación actualizada correctamente."), http.StatusSeeOther)
	}
}

func DeleteOperationHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id <= 0 {
			http.Redirect(w, r, "/operaciones?error="+url.QueryEscape("ID de operación inválido."), http.StatusSeeOther)
			return
		}

		affected, err := queries.DeleteOperacion(r.Context(), sqlc.DeleteOperacionParams{
			ID:     int32(id),
			UserID: user.ID,
		})
		if err != nil || affected == 0 {
			slog.Error("error eliminando operación", "id", id, "user_id", user.ID, "err", err)
			http.Redirect(w, r, "/operaciones?error="+url.QueryEscape("No se pudo eliminar la operación."), http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/operaciones?ok="+url.QueryEscape("Operación eliminada."), http.StatusSeeOther)
	}
}

type parsedOpInput struct {
	Fecha        time.Time
	Operation    string
	Ticker       string
	Instrumento  string
	MonedaPrecio string
	PrecioStr    string
	CantidadStr  string
	TotalUSDStr  string
	TotalARSStr  string
}

func parseOperationForm(r *http.Request, provider marketdata.Provider) (parsedOpInput, string) {
	if err := r.ParseForm(); err != nil {
		return parsedOpInput{}, "No se pudieron leer los datos del formulario."
	}

	ticker := strings.ToUpper(strings.TrimSpace(r.FormValue("ticker")))
	if ticker == "" || len(ticker) > 50 {
		return parsedOpInput{}, "Ingresá un ticker válido."
	}

	opType := strings.TrimSpace(r.FormValue("operation"))
	if opType != "Compra" && opType != "Venta" {
		return parsedOpInput{}, "El tipo debe ser Compra o Venta."
	}

	instrumento := strings.TrimSpace(r.FormValue("instrumento"))
	switch instrumento {
	case "Acciones", "RentaFija", "Criptomonedas":
	default:
		return parsedOpInput{}, "Instrumento inválido."
	}

	moneda := strings.ToUpper(strings.TrimSpace(r.FormValue("moneda_precio")))
	switch moneda {
	case "ARS", "USD", "USDT":
	default:
		moneda = "ARS"
	}

	fechaRaw := strings.TrimSpace(r.FormValue("fecha"))
	fecha, err := time.ParseInLocation("2006-01-02", fechaRaw, time.Local)
	if err != nil {
		return parsedOpInput{}, "Ingresá una fecha válida."
	}

	precio, err := parsePositiveFloat(r.FormValue("precio"), true)
	if err != nil {
		return parsedOpInput{}, "El precio debe ser un número mayor o igual a 0."
	}

	cantidad, err := parsePositiveFloat(r.FormValue("cantidad"), false)
	if err != nil {
		return parsedOpInput{}, "La cantidad debe ser un número mayor a 0."
	}

	usdRate := 1450.0
	if provider != nil {
		if rate, err := provider.GetUSDRate(r.Context()); err == nil && rate > 0 {
			usdRate = rate
		}
	}
	if rawCotiz := strings.TrimSpace(r.FormValue("cotizacion_usd")); rawCotiz != "" {
		if c, err := parsePositiveFloat(rawCotiz, false); err == nil {
			usdRate = c
		}
	}

	// En Renta Fija los precios de bonos suelen ser por 100 VN si el usuario opera por lámina,
	// pero en Operaciones el total sigue precio * cantidad (igual que el original).
	totalBase := precio * cantidad
	var totalARS, totalUSD float64
	if moneda == "ARS" {
		totalARS = totalBase
		totalUSD = totalBase / usdRate
	} else {
		totalUSD = totalBase
		totalARS = totalBase * usdRate
	}

	return parsedOpInput{
		Fecha:        fecha,
		Operation:    opType,
		Ticker:       ticker,
		Instrumento:  instrumento,
		MonedaPrecio: moneda,
		PrecioStr:    strconv.FormatFloat(precio, 'f', 4, 64),
		CantidadStr:  strconv.FormatFloat(cantidad, 'f', 8, 64),
		TotalUSDStr:  strconv.FormatFloat(totalUSD, 'f', 4, 64),
		TotalARSStr:  strconv.FormatFloat(totalARS, 'f', 4, 64),
	}, ""
}

func parsePositiveFloat(raw string, allowZero bool) (float64, error) {
	norm := strings.ReplaceAll(strings.TrimSpace(raw), ",", ".")
	v, err := strconv.ParseFloat(norm, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("invalid")
	}
	if allowZero {
		if v < 0 {
			return 0, fmt.Errorf("negative")
		}
	} else if v <= 0 {
		return 0, fmt.Errorf("non-positive")
	}
	return v, nil
}

func renderOperationsResponse(w http.ResponseWriter, r *http.Request, data views.PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	var err error
	if r.Header.Get("HX-Request") == "true" {
		err = views.OperationsTablePartial(data, true).Render(r.Context(), w)
	} else {
		err = views.OperationsPage(data).Render(r.Context(), w)
	}
	if err != nil {
		slog.Error("error renderizando vista de operaciones", "err", err)
	}
}

func buildFilterParams(
	userID int32,
	f views.FilterValues,
	page int,
	pageSize int,
) (sqlc.FilterOperacionesParams, string) {
	params := sqlc.FilterOperacionesParams{
		UserID:     userID,
		LimitRows:  int32(pageSize),
		OffsetRows: int32((page - 1) * pageSize),
	}

	var fechaDesde, fechaHasta time.Time
	if f.FechaDesde != "" {
		t, err := time.ParseInLocation("2006-01-02", f.FechaDesde, time.Local)
		if err != nil {
			return params, "La fecha 'Desde' no tiene un formato válido."
		}
		fechaDesde = t
		params.FechaDesde = sql.NullTime{Time: t, Valid: true}
	}

	if f.FechaHasta != "" {
		t, err := time.ParseInLocation("2006-01-02", f.FechaHasta, time.Local)
		if err != nil {
			return params, "La fecha 'Hasta' no tiene un formato válido."
		}
		fechaHasta = t
		params.FechaHasta = sql.NullTime{Time: t.AddDate(0, 0, 1), Valid: true}
	}

	if params.FechaDesde.Valid && params.FechaHasta.Valid && fechaDesde.After(fechaHasta) {
		return params, "La fecha 'Desde' no puede ser posterior a la fecha 'Hasta'."
	}

	if f.Tipo != "" {
		params.Tipo = sql.NullString{String: f.Tipo, Valid: true}
	}

	if f.Ticker != "" {
		params.Ticker = sql.NullString{String: f.Ticker, Valid: true}
	}

	return params, ""
}

type defaultTickerEntry struct {
	Ticker      string
	Nombre      string
	Instrumento string
}

var defaultTickerCatalog = []defaultTickerEntry{
	// Acciones / CEDEARs
	{Ticker: "NVDA", Nombre: "NVIDIA Corporation", Instrumento: "Acciones"},
	{Ticker: "AAPL", Nombre: "Apple Inc.", Instrumento: "Acciones"},
	{Ticker: "MSFT", Nombre: "Microsoft Corporation", Instrumento: "Acciones"},
	{Ticker: "GOOGL", Nombre: "Alphabet Inc.", Instrumento: "Acciones"},
	{Ticker: "SPY", Nombre: "SPDR S&P 500 ETF Trust", Instrumento: "Acciones"},
	{Ticker: "IBIT", Nombre: "iShares Bitcoin Trust ETF", Instrumento: "Acciones"},
	{Ticker: "MELI", Nombre: "MercadoLibre Inc.", Instrumento: "Acciones"},
	{Ticker: "KO", Nombre: "The Coca-Cola Company", Instrumento: "Acciones"},
	{Ticker: "AMZN", Nombre: "Amazon.com Inc.", Instrumento: "Acciones"},
	{Ticker: "TSLA", Nombre: "Tesla Inc.", Instrumento: "Acciones"},
	{Ticker: "META", Nombre: "Meta Platforms Inc.", Instrumento: "Acciones"},
	{Ticker: "BRK.B", Nombre: "Berkshire Hathaway Inc.", Instrumento: "Acciones"},
	{Ticker: "YPFD", Nombre: "YPF S.A.", Instrumento: "Acciones"},
	{Ticker: "GGAL", Nombre: "Grupo Financiero Galicia", Instrumento: "Acciones"},
	{Ticker: "PAMP", Nombre: "Pampa Energía S.A.", Instrumento: "Acciones"},

	// Renta Fija / Bonos / ONs
	{Ticker: "AL30", Nombre: "Bonar 2030 (Ley Argentina)", Instrumento: "RentaFija"},
	{Ticker: "GD30", Nombre: "Global 2030 (Ley NY)", Instrumento: "RentaFija"},
	{Ticker: "GD35", Nombre: "Global 2035 (Ley NY)", Instrumento: "RentaFija"},
	{Ticker: "AE38", Nombre: "Bonar 2038 (Ley Argentina)", Instrumento: "RentaFija"},
	{Ticker: "AL35", Nombre: "Bonar 2035 (Ley Argentina)", Instrumento: "RentaFija"},
	{Ticker: "YMCHO", Nombre: "ON YPF Clase XXVIII", Instrumento: "RentaFija"},
	{Ticker: "YMCQO", Nombre: "ON YPF Clase XXVI", Instrumento: "RentaFija"},
	{Ticker: "DNCAO", Nombre: "ON Edenor", Instrumento: "RentaFija"},
	{Ticker: "BPO27", Nombre: "BOPREAL Serie 2027", Instrumento: "RentaFija"},
	{Ticker: "TX26", Nombre: "Boncer 2026 (CER)", Instrumento: "RentaFija"},

	// Criptomonedas
	{Ticker: "BTC", Nombre: "Bitcoin", Instrumento: "Criptomonedas"},
	{Ticker: "ETH", Nombre: "Ethereum", Instrumento: "Criptomonedas"},
	{Ticker: "SOL", Nombre: "Solana", Instrumento: "Criptomonedas"},
	{Ticker: "BNB", Nombre: "BNB", Instrumento: "Criptomonedas"},
	{Ticker: "ADA", Nombre: "Cardano", Instrumento: "Criptomonedas"},
	{Ticker: "XRP", Nombre: "XRP", Instrumento: "Criptomonedas"},
	{Ticker: "LINK", Nombre: "Chainlink", Instrumento: "Criptomonedas"},
	{Ticker: "DOT", Nombre: "Polkadot", Instrumento: "Criptomonedas"},
}

func defaultTickerName(ticker string) string {
	upper := strings.ToUpper(strings.TrimSpace(ticker))
	for _, item := range defaultTickerCatalog {
		if item.Ticker == upper {
			return item.Nombre
		}
	}
	return upper
}

func buildTickerOptions(dbRows []sqlc.GetTickerSuggestionsRow) []views.TickerOption {
	catalogNames := make(map[string]string, len(defaultTickerCatalog))
	for _, item := range defaultTickerCatalog {
		catalogNames[item.Ticker] = item.Nombre
	}

	dbOptions := make([]views.TickerOption, 0, len(dbRows))
	seen := make(map[string]int, len(dbRows)+len(defaultTickerCatalog))

	for _, row := range dbRows {
		ticker := strings.ToUpper(strings.TrimSpace(row.Ticker))
		if ticker == "" {
			continue
		}
		nombre := strings.TrimSpace(row.Nombre)
		if nombre == "" || strings.EqualFold(nombre, ticker) {
			if fallbackName, ok := catalogNames[ticker]; ok {
				nombre = fallbackName
			} else if nombre == "" {
				nombre = ticker
			}
		}
		instrumento := strings.TrimSpace(row.Instrumento)
		if instrumento == "" {
			instrumento = "Acciones"
		}

		opt := views.TickerOption{
			Ticker:           ticker,
			Nombre:           nombre,
			Instrumento:      instrumento,
			InstrumentoLabel: views.FormatInstrumento(instrumento),
			UsoCount:         row.UsoCount,
		}

		if idx, exists := seen[ticker]; exists {
			if opt.UsoCount > dbOptions[idx].UsoCount {
				dbOptions[idx] = opt
			}
			continue
		}
		seen[ticker] = len(dbOptions)
		dbOptions = append(dbOptions, opt)
	}

	sort.SliceStable(dbOptions, func(i, j int) bool {
		if dbOptions[i].UsoCount != dbOptions[j].UsoCount {
			return dbOptions[i].UsoCount > dbOptions[j].UsoCount
		}
		return dbOptions[i].Ticker < dbOptions[j].Ticker
	})

	options := make([]views.TickerOption, 0, len(dbOptions)+len(defaultTickerCatalog))
	options = append(options, dbOptions...)

	for _, item := range defaultTickerCatalog {
		if _, exists := seen[item.Ticker]; exists {
			continue
		}
		seen[item.Ticker] = len(options)
		options = append(options, views.TickerOption{
			Ticker:           item.Ticker,
			Nombre:           item.Nombre,
			Instrumento:      item.Instrumento,
			InstrumentoLabel: views.FormatInstrumento(item.Instrumento),
			UsoCount:         0,
		})
	}

	return options
}
