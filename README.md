# TrackInv

**TrackInv** es una plataforma web para gestionar y analizar carteras de inversión en un solo lugar, orientada al inversor argentino. Permite organizar acciones, CEDEARs, renta fija, criptomonedas, stablecoins y liquidez, con seguimiento en pesos (ARS) y dólares (USD) y cotizaciones en vivo del dólar.

El proyecto está construido en **Go**, con **PostgreSQL**, **sqlc**, **templ**, **HTMX** y **Tailwind CSS v4**, y se ejecuta mediante **Docker Compose**.

> [!NOTE]
> El código activo del proyecto se encuentra en la rama `dev`. Para ver el detalle de mejoras pendientes y próximos hitos, consultá [faltantes.md](faltantes.md).

---

## Funcionalidades implementadas

- **Landing y Autenticación:** registro, inicio de sesión con email/contraseña, **Google Identity Services**, cierre de sesión y sesiones persistidas en PostgreSQL con cookies `HttpOnly`. Al iniciar sesión o registrarse redirige automáticamente a `/dashboard`.
- **Dashboard (`/dashboard`):** capital total en USD/ARS, rendimiento anualizado (**TEA/TNA**), rendimiento bruto, edición inline de **liquidez**, panel interactivo de **cotizaciones del dólar en vivo desde DolarAPI** (`OFICIAL`, `BLUE`, `MEP`, `CCL`, `CRIPTO`) con selector de dólar de referencia persistido en cookie, gráfico **Donut SVG** de distribución de cartera, curva **SVG** de evolución vs. depositado (`3M`, `6M`, `1A`, `TODO`) y resumen de depósitos.
- **Operaciones (`/operaciones`):** alta, edición y eliminación de compras y ventas con creación automática en `activos_financieros`, paginación y **panel de filtros desplegable** vía HTMX (por ticker, tipo Compra/Venta y rango de fechas).
- **Acciones / CEDEARs (`/acciones`):** 6 KPIs (tenencia, rendimiento en moneda y %, variación diaria, Top Ganador y Top Perdedor), cálculo cronológico de **PPC ponderado** considerando `ratio_conversion`, buscador en vivo, toggle **USD/ARS** y columnas ordenables vía HTMX.
- **Renta Fija (`/renta`):** tenencias de bonos y ONs en USD y ARS, filtro por moneda (`Todos / USD / ARS`), cálculo de **TIR (XIRR)**, cronograma editable de cupones/amortizaciones y gráfico de flujo de fondos mensual proyectado.
- **Criptomoneda (`/cripto`):** valuación de criptoactivos con toggle **USD/ARS**, búsqueda en vivo, Top Ganador/Perdedor y CRUD completo de **Stablecoins (liquidez)**.
- **Depósitos (`/depositos`):** registro de depósitos y retiros mensuales con conversión automática ARS/USD usando el dólar de referencia activo, filtro por fechas y eliminación de movimientos.
- **Realizados (`/realizados`):** historial de ventas cerradas con cálculo cronológico de costo, utilidad, rendimiento en USD/ARS, días de tenencia y filtros por ticker y fecha.
- **Mi cuenta (`/perfil`, `/password`):** edición de perfil, resumen de actividad, cambio de contraseña con validación fuerte (`bcrypt`), eliminación de cuenta y selector de modo claro/oscuro.

---

## Estructura del proyecto

```text
Trackinv/
├── api/
│   └── Dockerfile                  # Build multi-stage del binario Go (imagen final Alpine)
├── assets/
│   └── css/
│       └── input.css               # Fuente de estilos de Tailwind CSS v4
├── cmd/
│   └── server/
│       ├── main.go                 # Arranque del servidor HTTP, logs, conexión a DB y graceful shutdown
│       └── routes.go               # Registro de rutas públicas, auth y protegidas
├── db/
│   ├── schema/
│   │   └── schema.sql              # Esquema inicial de PostgreSQL
│   ├── queries/
│   │   ├── user.sql                # Consultas SQL de usuarios y sesiones
│   │   ├── operations.sql          # Consultas SQL de operaciones y filtros
│   │   └── portfolio.sql           # Consultas SQL de cartera, depósitos, renta fija, stablecoins y evoluciones
│   ├── seed/
│   │   └── demo.sql                # Datos de ejemplo (cartera completa para probar todas las vistas)
│   └── sqlc/                       # Código Go generado por sqlc
├── internal/
│   ├── auth/
│   │   ├── middleware.go           # Middleware RequireAuth y helper UsuarioActual
│   │   └── session.go              # Gestión de sesiones por cookie (CrearSesion, CerrarSesion, EstaAutenticado)
│   ├── config/
│   │   └── config.go               # Carga de variables de entorno
│   ├── handlers/                   # Handlers HTTP: auth, dashboard, operation, acciones, rentafija, cripto, depositos, realizados, account, dollar_pref
│   ├── marketdata/
│   │   ├── provider.go             # Interfaces Provider y DollarRatesProvider + wrapper WithUSDRate
│   │   ├── models.go               # Modelos Quote y DollarQuote
│   │   ├── dolarapi/
│   │   │   └── client.go           # Cliente HTTP de DolarAPI con caché TTL (5 min) y fallback
│   │   └── mock/
│   │       └── client.go           # Cotizaciones mock de acciones, bonos, cripto y fallback de dólares
│   ├── services/                   # Lógica de negocio: dashboard, acciones, rentafija, cripto, realizados
│   └── views/                      # Vistas templ + ViewModels por módulo (app, landing, auth, dashboard, operation, acciones, rentafija, cripto, depositos, realizados, account)
├── static/
│   ├── css/                        # output.css (compilado), auth.css
│   ├── images/                     # Logos y capturas del dashboard (light/dark)
│   └── js/                         # htmx.min.js, auth.js, auth-modal.js, site-header.js
├── test/
│   ├── Dockerfile                  # Imagen de Hurl para pruebas HTTP
│   └── requests.hurl               # Suite de pruebas HTTP (healthcheck, landing y auth)
├── tools/                          # Binarios locales auxiliares (tailwindcss, hurl)
├── about.html                      # Página estática /about
├── docker-compose.yml              # Orquestación de los servicios api y db
├── faltantes.md                    # Hoja de ruta y pendientes
├── makefile                        # Comandos de setup, generación de código, seed y Docker
├── sqlc.yaml                       # Configuración de sqlc
├── go.mod / go.sum                 # Dependencias del módulo trackinv.com (Go 1.26)
└── .env.example                    # Plantilla de variables de entorno
```

---

## Stack tecnológico

- **Backend:** Go `1.26`, `net/http` (stdlib), `log/slog` (texto en desarrollo, JSON en producción)
- **Base de datos y acceso a datos:** PostgreSQL `15`, `sqlc`, `lib/pq` / `pgx/v5`
- **Vistas y frontend:** `templ`, **HTMX** (servido localmente desde `static/js/htmx.min.js`), **Tailwind CSS v4**, SVG nativo para gráficos y JavaScript vanilla mínimo
- **Autenticación:** sesiones con token hasheado en cookie (`HttpOnly`, `SameSite=Lax`), `bcrypt`, y **Google Identity Services**
- **Cotizaciones:** integración en vivo con **DolarAPI** (`https://dolarapi.com/v1/dolares`) + proveedor mock desacoplado para activos
- **Infraestructura y testing:** Docker, Docker Compose, `go test`, **Hurl**

---

## Rutas disponibles

### Públicas y Autenticación

| Método y ruta | Descripción |
| :--- | :--- |
| `GET /healthz` | Verifica que la API y la conexión a PostgreSQL estén activas (`200 ok`). |
| `GET /` | Landing pública; detecta sesión activa mediante `auth.EstaAutenticado`. |
| `GET /about` | Sirve la página estática `about.html`. |
| `GET /static/` | Archivos estáticos (CSS, JS e imágenes). |
| `POST /auth/signup` | Registro de usuario. Crea sesión y devuelve `HX-Redirect: /dashboard`. |
| `POST /auth/login` | Inicio de sesión con email y contraseña (valida bloqueo temporal, estado y credenciales) y devuelve `HX-Redirect: /dashboard`. |
| `POST /auth/logingoogle` | Inicio de sesión / vinculación mediante Google Identity Services; redirige a `/dashboard`. |
| `POST /auth/logout` | Cierra la sesión activa y redirige a `/`. |

### Protegidas (requieren sesión activa)

| Método y ruta | Descripción |
| :--- | :--- |
| `GET /dashboard` | Resumen general de cartera, gráficos SVG y cotizaciones del dólar (`?currency=USD\|ARS&range=3M\|6M\|1A\|TODO&dolar=oficial\|blue\|mep\|ccl\|cripto`). |
| `POST /dashboard/liquidez` | Actualiza la liquidez disponible en ARS y USD del usuario. |
| `GET /operaciones` | Listado paginado de operaciones con panel desplegable de filtros HTMX (`ticker`, `tipo`, `fecha_desde`, `fecha_hasta`). |
| `POST /operaciones` | Carga una nueva operación (y da de alta el activo si no existe). |
| `POST /operaciones/{id}/editar` | Edita una operación existente. |
| `POST /operaciones/{id}/eliminar` | Elimina una operación del usuario. |
| `GET /acciones` | Cartera de Acciones / CEDEARs con KPIs, buscador, ordenamiento y toggle USD/ARS. |
| `GET /renta` | Cartera de Renta Fija (bonos y ONs), filtro por moneda, TIR y flujo proyectado. |
| `POST /renta/{ticker}/pagos` | Agrega un cupón/amortización al cronograma de un bono. |
| `POST /renta/pagos/{id}/eliminar` | Elimina un pago del cronograma de renta fija. |
| `GET /cripto` | Cartera de criptomonedas y tabla de stablecoins. |
| `POST /cripto/stablecoins` | Crea o actualiza la tenencia de una stablecoin. |
| `POST /cripto/stablecoins/{ticker}/eliminar` | Elimina una stablecoin. |
| `GET /depositos` | Historial de depósitos y retiros mensuales con filtro por fechas. |
| `POST /depositos` | Registra un depósito o retiro mensual. |
| `POST /depositos/{id}/eliminar` | Elimina un movimiento de depósito/retiro. |
| `GET /realizados` | Ventas realizadas con utilidad, rendimiento y filtros por ticker y fechas. |
| `GET /perfil`, `POST /perfil`, `POST /perfil/eliminar` | Consulta, edición y baja de perfil de usuario. |
| `GET /password`, `POST /password` | Cambio de contraseña para cuentas locales. |

---

## Módulo `marketdata`

La obtención de precios está desacoplada detrás de `internal/marketdata/`:

- **`provider.go` y `models.go`:** definen las interfaces `Provider` (`GetQuote`, `GetUSDRate`), `DollarRatesProvider` (`GetDollarRates`) y el helper `WithUSDRate`.
- **`dolarapi/client.go`:** consulta `https://dolarapi.com/v1/dolares` para obtener **Oficial, Blue, MEP (Bolsa), CCL (Contado con liquidación) y Cripto**, con caché en memoria de 5 minutos, cooldown ante errores y fallback automático si no hay red. El tipo de dólar elegido desde el Dashboard se guarda en la cookie `trackinv_usd_ref` y se aplica a todas las vistas.
- **`mock/client.go`:** provee cotizaciones simuladas para acciones/CEDEARs, bonos/ONs y criptomonedas (y fallback de dólares), listo para reemplazarse por APIs de mercado reales.

---

## Configuración (`.env`)

Antes de levantar los servicios, copiá la plantilla `.env.example` a `.env` y completá los valores:

```bash
cp .env.example .env
```

Variables disponibles:

- `ENV`: entorno de ejecución (`development` o `production`).
- `PORT`: puerto del servidor HTTP (por defecto `8080`).
- `DB_USER`, `DB_PASSWORD`, `DB_NAME`: credenciales usadas por el contenedor `db` de PostgreSQL.
- `DATABASE_URL`: cadena de conexión utilizada por la API. En desarrollo, si queda vacía, `internal/config` usa `postgres://postgres:postgres@db:5432/apirest?sslmode=disable`.
- `GOOGLE_CLIENT_ID`: requerido para habilitar el inicio de sesión con Google (si no se define, la API inicia igual pero registra una advertencia).

---

## Ejecución del proyecto

1. **Clonar el repositorio y cambiar a la rama `dev`:**

   ```bash
   git clone https://github.com/MartinoMasson/Trackinv-GO.git
   cd Trackinv-GO
   git checkout dev
   ```

2. **Crear el archivo `.env`:**

   ```bash
   cp .env.example .env
   ```

3. **Instalar herramientas locales (solo la primera vez):**

   ```bash
   make setup
   ```

   Instala `sqlc` y `templ` en `$(go env GOPATH)/bin`.

4. **Generar código y levantar el entorno con Docker:**

   ```bash
   make build        # ejecuta sqlc generate, templ generate y docker compose up --build db api
   ```

5. **Cargar datos de demostración (opcional):**

   ```bash
   make seed
   ```

   Ejecuta [db/seed/demo.sql](db/seed/demo.sql) sobre PostgreSQL:
   - Carga activos, 22 operaciones (compras y ventas), tenencias de Acciones/CEDEARs, Renta Fija con cronograma de pagos, Criptomonedas, Stablecoins, liquidez, 12 meses de depósitos/retiros y evolución histórica.
   - Si ya existe al menos un usuario en la base, carga los datos en el primer usuario registrado; si la tabla `users` está vacía, crea el usuario `demo@trackinv.com` con contraseña `Trackinv123!`.
   - Es idempotente (no duplica operaciones si el usuario ya tiene registros).

6. **Abrir en el navegador:**

   [http://localhost:8080](http://localhost:8080)

### Comandos útiles del `makefile`

- `make sqlc` — regenera el código Go en `db/sqlc/` a partir de `db/queries/` y `db/schema/`.
- `make templ` — regenera las vistas `*_templ.go` a partir de los archivos `.templ`.
- `make seed` — carga el dataset de ejemplo en la base de datos en ejecución.
- `make build` / `make up` — regenera código y levanta `db` y `api` con Docker Compose.
- `make stop` / `make down` — detiene los contenedores.
- `make clean` — elimina contenedores y volumen de PostgreSQL (`docker compose down -v`).
- `make full-reset` — resetea la base de datos y vuelve a construir todo.

Para recompilar Tailwind CSS manualmente en Windows:

```bash
./tools/tailwindcss-windows-x64.exe -i ./assets/css/input.css -o ./static/css/output.css --minify
```

---

## Pruebas

### Tests unitarios en Go

```bash
go test ./...
```

Cubren servicios de cartera (`acciones`, `cripto`, `rentafija`, `realizados`, `dashboard`), filtros y preferencias de dólar en handlers, cliente `dolarapi` (caché TTL y fallback) y renderizado de vistas `templ`.

### Pruebas HTTP con Hurl

El directorio `test/` incluye [test/requests.hurl](test/requests.hurl) para validar `/healthz`, la landing pública y el flujo de registro, login (verificando redirección a `/dashboard`), errores HTTP y logout.

> Ejecutar sobre una base de datos de pruebas y pasar un `email` nuevo en cada corrida.

```bash
docker build -t trackinv-tests ./test
docker run --rm --network host trackinv-tests \
  --test --error-format long \
  --variable host=http://localhost:8080 \
  --variable email=prueba@example.com \
  /app/requests.hurl
```

---

## Requisitos

- **Docker** y **Docker Compose**
- **Go 1.26+** (para ejecutar `make setup`, `sqlc`, `templ` y `go test` de forma local)

---

## Autor

Martino Masson

Repositorio: [GitHub - Trackinv-GO](https://github.com/MartinoMasson/Trackinv-GO)
