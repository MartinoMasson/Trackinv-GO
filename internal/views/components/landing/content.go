package landing

import (
	"fmt"
	"time"
)

type HomeContent struct {
	Hero             HeroContent
	DashboardPreview DashboardPreviewContent
	Features         FeaturesContent
	Steps            HowItWorksContent
	Footer           FooterContent
	FX               []FXItem
}

type FooterContent struct {
	Descripcion string
	Columnas    []FooterColumn
	Copyright   string
	Disclaimer  string
}

func DefaultHomeContent() HomeContent {
	return HomeContent{
		Hero: HeroContent{
			Badge:           "Tu cartera, sincronizada al instante",
			TituloPre:       "El control de tus inversiones en",
			TituloDestacado: "un solo lugar",
			TituloPost:      ".",
			Parrafo:         "Gestioná tu patrimonio sin complicaciones. Con Trackinv organizás acciones, cedears, renta fija, criptomonedas y efectivo en una sola plataforma. Analizá el crecimiento de tu cartera en pesos y en dólares con datos del mercado al instante.",
		},

		DashboardPreview: DashboardPreviewContent{
			UrlBarra: "app.trackinv.com/dashboard",
			ImgLight: PreviewImage{
				Src: "/static/images/trackinv-dashboard-light.png",
				Alt: "Dashboard de Trackinv mostrando capital, inversiones y distribución de la cartera",
			},
			ImgDark: PreviewImage{
				Src: "/static/images/trackinv-dashboard-dark.png",
				Alt: "Dashboard de Trackinv en modo oscuro mostrando capital, inversiones y distribución de la cartera",
			},
		},

		Features: FeaturesContent{
			Eyebrow: "El producto",
			Titulo:  "Un tracker pensado para el inversor argentino",
			Parrafo: "Dejá las planillas. Trackinv reúne todos tus instrumentos y te muestra qué está pasando con tu plata, con la precisión de un panel profesional.",
			Items: []FeatureItem{
				{
					Icon:  "LineChart",
					Title: "Capital vs depositado",
					Desc:  "Comparé lo que invertiste con el valor real de tu cartera a hoy.",
				},
				{
					Icon:  "PieChart",
					Title: "Distribución de activos",
					Desc:  "Diversificación al alcance de un vistazo. Analizá la exposición de tu portafolio y mantené el equilibrio ideal entre acciones, renta fija, cripto, liquidez y stablecoins.",
				},
				{
					Icon:  "Landmark",
					Title: "Renta fija y depósitos",
					Desc:  "Visualizá la TIR de tu cartera. Mantené el control de tus bonos, obligaciones negociables y plazos fijos, calculá tu rendimiento real y anticipate a cada pago con un flujo de fondos claro y organizado.",
				},
				{
					Icon:  "Bitcoin",
					Title: "Cripto y Stablecoins",
					Desc:  "No dejes a tus criptoactivos afuera. Integrá tus tenencias al resto de tu patrimonio y hacé un seguimiento en tiempo real con precios en vivo. Historial de operaciones y PyL.",
				},
				{
					Icon:  "Repeat",
					Title: "Operaciones y realizados",
					Desc:  "Registrá tus compras y ventas. Trackinv calcula automáticamente tus ganancias o pérdidas realizadas y no realizadas.",
				},
				{
					Icon:  "Wallet",
					Title: "ARS/USD",
					Desc:  "Cambiá la vista entre ARS y USD al instante. Comparé con dólar Oficial, Blue, MEP, CCL y Cripto siempre actualizados.",
				},
			},
		},

		Steps: HowItWorksContent{
			Eyebrow: "Cómo funciona",
			Titulo:  "Empezá a trackear en 3 pasos",
			Items: []HowItWorksItem{
				{
					Step:  "01",
					Title: "Cargá tus operaciones",
					Desc:  "Registrá compras, ventas y depósitos de cada instrumento. Podés arrancar con tu cartera actual en minutos.",
				},
				{
					Step:  "02",
					Title: "Trackinv valúa todo",
					Desc:  "Aplicamos cotizaciones Oficial, Blue, MEP, CCL y Crypto para valuar tu cartera en pesos y en dólares.",
				},
				{
					Step:  "03",
					Title: "Seguí tu rendimiento",
					Desc:  "Mirá tu capital, tu ganancia realizada y no realizada, y la distribución en un dashboard claro.",
				},
			},
		},

		Footer: FooterContent{
			Descripcion: "El tracker de activos financieros que ordena tu cartera y te muestra tu rendimiento real, en pesos y en dólares.",
			Columnas: []FooterColumn{
				{
					Title: "Producto",
					Links: []FooterLink{
						{Label: "Dashboard", Href: "/dashboard"},
						{Label: "Operaciones", Href: "/dashboard"},
						{Label: "Acciones / Cedears", Href: "/dashboard"},
						{Label: "Renta Fija", Href: "/dashboard"},
						{Label: "Criptomoneda", Href: "/dashboard"},
					},
				},
				{
					Title: "Recursos",
					Links: []FooterLink{
						{Label: "Cómo funciona", Href: "#como-funciona"},
						{Label: "Cotizaciones", Href: "/cotizaciones"},
						{Label: "Ayuda", Href: "/ayuda"},
						{Label: "Blog", Href: "/blog"},
					},
				},
				{
					Title: "Empresa",
					Links: []FooterLink{
						{Label: "Sobre Trackinv", Href: "/sobre-nosotros"},
						{Label: "Contacto", Href: "/contacto"},
						{Label: "Términos", Href: "/terminos"},
						{Label: "Privacidad", Href: "/privacidad"},
					},
				},
			},
			Copyright: fmt.Sprintf(
				"© %d Trackinv · Financial Asset Tracker",
				time.Now().Year(),
			),
			Disclaimer: "Hecho para inversores. No constituye asesoramiento financiero.",
		},

		FX: []FXItem{
			{Label: "MEP", Value: "-"},
			{Label: "CCL", Value: "-"},
			{Label: "BLUE", Value: "-"},
			{Label: "OFICIAL", Value: "-"},
			{Label: "CRIPTO", Value: "-"},
		},
	}
}
