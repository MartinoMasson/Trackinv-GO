package handlers

import (
	"net/http"

	"trackinv.com/internal/marketdata"
)

const dollarPrefCookieName = "trackinv_usd_ref"

// resolveDollarPreference lee el tipo de dólar elegido desde ?dolar= (y lo persiste en cookie),
// o bien desde la cookie guardada; por defecto devuelve MEP.
func resolveDollarPreference(w http.ResponseWriter, r *http.Request) string {
	if raw := r.URL.Query().Get("dolar"); marketdata.IsValidDollarCode(raw) {
		code := marketdata.NormalizeDollarCode(raw)
		if w != nil {
			http.SetCookie(w, &http.Cookie{
				Name:     dollarPrefCookieName,
				Value:    code,
				Path:     "/",
				MaxAge:   30 * 24 * 60 * 60,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
			})
		}
		return code
	}

	if c, err := r.Cookie(dollarPrefCookieName); err == nil && marketdata.IsValidDollarCode(c.Value) {
		return marketdata.NormalizeDollarCode(c.Value)
	}

	return marketdata.DefaultDollarCode
}

// userMarketProvider adapta el Provider según la preferencia de dólar guardada del usuario.
func userMarketProvider(r *http.Request, base marketdata.Provider) marketdata.Provider {
	if base == nil {
		return nil
	}
	code := resolveDollarPreference(nil, r)
	dp, ok := base.(marketdata.DollarRatesProvider)
	if !ok {
		return base
	}
	quotes, err := dp.GetDollarRates(r.Context())
	if err != nil {
		return base
	}
	if q, found := marketdata.FindDollarQuote(quotes, code); found && q.EffectiveRate() > 0 {
		return marketdata.WithUSDRate(base, q.EffectiveRate())
	}
	return base
}
