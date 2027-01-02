# Faltantes — Migración TrackInv (Node.js + React → Go + templ + HTMX)

Comparativa entre el proyecto original en Node.js (`c:\Users\marti\Desktop\Codigo\Sistemas\Nico\Trackinv`) y esta versión en Go (`Trackinv-GO`).

---

## 1. Ya implementado en Go (y mejoras sobre la versión Node.js)

| Módulo | Ruta | Estado | Mejoras incorporadas en Go |
| :--- | :--- | :--- | :--- |
| **Landing & Auth** | `/`, `/auth/*` | ✅ Completo | Registro, login, Google Identity Services, logout y sesiones en PostgreSQL con cookies `HttpOnly`. |
| **Layout de App** | Todas las vistas autenticadas | ✅ Completo | Header de dos filas con logo, pestañas asimétricas, modo claro/oscuro y menú `Mi cuenta` sin bundle JS pesado. |
| **Dashboard** | `GET /dashboard`, `POST /dashboard/liquidez` | ✅ Completo | Resuelve todo en **1 sola respuesta SSR** (en Node/React hacía 9 requests), gráfico donut y curva de evolución en **SVG puro** sin librerías externas, fila `TOTAL` en la tabla de distribución y tipo de cambio unificado. |
| **Operaciones** | `GET/POST /operaciones`, editar y eliminar | ✅ Completo | **Filtros combinables** vía HTMX (rango de fecha, Compra/Venta, Ticker, monto mínimo/máximo en ARS y USD) + paginación + alta/edición/borrado con alta automática de `activos_financieros`. |
| **Acciones / Cedears** | `GET /acciones` | ✅ Completo | 6 KPIs, buscador en vivo, toggle **USD/ARS**, columnas ordenables vía HTMX, cálculo cronológico de **PPC ponderado** con `ratio_conversion`. |
| **Renta Fija** | `GET /renta`, `POST /renta/{ticker}/pagos`, eliminar pago | ✅ Completo | KPIs por moneda, filtro `Todos / USD / ARS`, cálculo de **TIR (XIRR)**, editor de cronograma de cupones/amortizaciones y gráfico de flujo mensual proyectado. |
| **Criptomoneda** | `GET /cripto`, CRUD de stablecoins | ✅ Completo | KPIs + Top Ganador/Perdedor, CRUD completo de **Stablecoins (liquidez)**, búsqueda en vivo y **toggle USD/ARS** (mejora pendiente en la versión Node). |
| **Depósitos** | `GET/POST /depositos`, eliminar movimiento | ✅ Completo | Formularios de depósito y retiro mensual con conversión automática, **filtro por fechas** y **eliminación de movimientos** (resuelve deuda 4.1 y 4.5 del proyecto original). |
| **Realizados** | `GET /realizados` | ✅ Completo | Cálculo cronológico de utilidad y rendimiento USD/ARS en ventas + KPIs + **filtros por ticker y fecha** (mejora pendiente en Node). |
| **Mi cuenta** | `GET/POST /perfil`, `GET/POST /password` | ✅ Completo | Edición de nombre, estado de cuenta, métricas de actividad, eliminación de cuenta y cambio de contraseña con validación fuerte + `bcrypt`. |

---

## 2. Excluido por ahora (cotizaciones en tiempo real)

Según lo acordado, la obtención de precios reales queda desacoplada detrás de `internal/marketdata.Provider` (actualmente usando `internal/marketdata/mock`):

- [ ] **Cotizaciones de acciones / CEDEARs** (Yahoo Finance / Finnhub / FMP / Data912) con caché TTL en memoria o Redis.
- [ ] **Cotizaciones de bonos y ONs argentinos** (Data912 / Rava) y **dólares** (MEP, CCL, Blue, Oficial) con selector de tipo de cambio preferido por usuario.
- [ ] **Cotizaciones de criptomonedas** (Binance / CoinGecko).
- [ ] **Metadata automática de activos** (nombre de empresa, sector, país y `ratio_conversion` oficial de CEDEARs al cargar un ticker nuevo).

---

## 3. Faltantes para próximas iteraciones

### 3.1 Prioridad Alta (Core de producto)

- [ ] **Worker programado de snapshots de `evoluciones` (`cmd/worker/`)**
  - Hoy la tabla `evoluciones` se lee en el Dashboard pero no hay un proceso que guarde automáticamente el cierre mensual/diario de la cartera (en el proyecto Node solo se guardaba al abrir el Dashboard, generando huecos si no entrabas). `cmd/worker` ya existe como carpeta vacía lista para esto.
- [ ] **Persistencia / sincronización de `operaciones_realizadas` y validaciones de negocio avanzadas**
  - Detección de operaciones duplicadas (con confirmación del usuario).
  - Validación de venta mayor a la tenencia disponible y restricción opcional de borrado luego de 24 hs.
  - Registro opcional de **comisiones e impuestos** y **dividendos cobrados** (requiere agregar columnas/tablas en `db/schema/schema.sql`).
- [ ] **Importación y exportación de operaciones (CSV / Excel)**
  - En la versión Node existe `backend/src/import/` (`ImportarOperaciones` en Perfil) para importar planillas de brokers. Falta portar el parser CSV/XLSX a Go y agregar exportación a CSV en Operaciones, Depósitos y Realizados.
- [ ] **Verificación de email y recuperación de contraseña**
  - `auth.go` ya genera `verification_token` y `verification_expira`, y existen las queries `VerifyUserEmail` / `UpdateVerificationToken`, pero falta el envío real por SMTP/Resend, la ruta `GET /verificar-email`, el reenvío (`POST /auth/reenviar-verificacion`) y el flujo de "Olvidé mi contraseña".

### 3.2 Prioridad Media (Administración y Suscripciones)

- [ ] **Panel de Administración (`/admin`)**
  - Middleware `RequireAdmin` verificando `user.Role == "ADMIN"`.
  - Gestión de usuarios (`/admin/users`: listar, cambiar rol/estado, crear/eliminar) — las queries `GetUsers`, `UpdateUserEstado`, `CreateAdmin` ya existen en `db/queries/user.sql`.
  - Gestión de planes (`/admin/planes`: CRUD de `plans` y `plan_features`, hoy las tablas existen en `schema.sql` pero sin queries ni handlers).
  - Configuración de la landing (`/admin/configHome`).
- [ ] **Suscripciones y facturación real**
  - Conexión de planes en la landing (`HomeHandler` hoy pasa `planes := []landing.Plan{}` vacío).
  - Gestión de suscripciones (`subscriptions`: alta, cambio de plan, cancelación de renovación automática) e integración con pasarela de pagos (Mercado Pago / Stripe) y datos fiscales.
- [ ] **Avatar de usuario**
  - Subida y almacenamiento de imagen de perfil (local o S3/R2) conectada a `users.avatar_url`.

### 3.3 Prioridad Baja (Calidad, UX y Deploy)

- [ ] **Migraciones versionadas de DB**
  - Hoy `db/schema/schema.sql` solo corre al inicializar un volumen vacío de PostgreSQL. Conviene sumar `goose` o `golang-migrate` para evolucionar el esquema sin perder datos.
- [ ] **Tests de integración contra PostgreSQL real**
  - Ya existen tests unitarios en `internal/handlers`, `internal/services` e `internal/views/*`. Faltan tests de integración que ejecuten las queries de `db/sqlc/` contra una base Postgres de prueba y ampliar la suite `test/requests.hurl` a las nuevas rutas protegidas.
- [ ] **Optimización de la Landing**
  - Convertir `trackinv-dashboard-light.png` y `trackinv-dashboard-dark.png` a WebP/AVIF y servirlas con `<picture>`.
  - Agregar páginas reales para Términos, Privacidad y Contacto (links del footer) y favicon / meta Open Graph.
- [ ] **Alertas de próximos vencimientos y cupones de Renta Fija**
  - Notificaciones en pantalla o por email cuando se acerque una fecha de pago en `pagos_renta_fija`.
