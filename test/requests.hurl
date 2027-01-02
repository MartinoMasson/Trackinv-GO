# TrackInv - pruebas HTTP sin Google
# Ejecutar en una base de datos de pruebas.
# Pasar host y email por CLI. Usar un email NUEVO en cada ejecucion.
# Los asserts de errores requieren habilitar views.AlertError en los handlers.
# El login correcto requiere una cuenta habilitada para iniciar sesion.

# 01. Servidor disponible
GET {{host}}/healthz
HTTP 200
[Asserts]
body contains "ok"

# 02. Landing publica
GET {{host}}/
HTTP 200
[Asserts]
body contains "TrackInv"

# 03. Registro con campos vacios
POST {{host}}/auth/signup
[Form]
name:
email:
password:
confirm_password:
HTTP 400
[Asserts]
body contains "Completa todos los campos"

# 04. Registro con passwords diferentes
POST {{host}}/auth/signup
[Form]
name: Prueba TrackInv
email: diferente@example.com
password: Trackinv123!
confirm_password: OtraClave123!
HTTP 400
[Asserts]
body contains "Las contraseñas no coinciden"

# 05. Registro con password debil
POST {{host}}/auth/signup
[Form]
name: Prueba TrackInv
email: debil@example.com
password: abc
confirm_password: abc
HTTP 400
[Asserts]
body contains "al menos 8 caracteres"

# 06. Registro valido (crea un usuario real)
POST {{host}}/auth/signup
[Form]
name: Usuario Prueba
email: {{email}}
password: Trackinv123!
confirm_password: Trackinv123!
HTTP 200
[Asserts]
header "HX-Redirect" == "/dashboard"

# 07. Registro duplicado
POST {{host}}/auth/signup
[Form]
name: Usuario Duplicado
email: {{email}}
password: Trackinv123!
confirm_password: Trackinv123!
HTTP 409
[Asserts]
body contains "Ya existe una cuenta con ese email"

# 08. Logout de la sesion creada en registro
POST {{host}}/auth/logout
HTTP 303
[Asserts]
header "Location" == "/"

# 09. Login con campos vacios
POST {{host}}/auth/login
[Form]
email:
password:
HTTP 400
[Asserts]
body contains "Completa email y contraseña"

# 10. Login con usuario inexistente
POST {{host}}/auth/login
[Form]
email: inexistente-trackinv@example.com
password: Trackinv123!
HTTP 401
[Asserts]
body contains "Email o contraseña incorrectos"

# 11. Login con password incorrecto
POST {{host}}/auth/login
[Form]
email: {{email}}
password: Incorrecta123!
HTTP 401
[Asserts]
body contains "Email o contraseña incorrectos"

# 12. Login correcto: solo pasa si la cuenta esta autorizada para iniciar sesion.
# Con verificacion de email obligatoria, verificar primero al usuario.
POST {{host}}/auth/login
[Form]
email: {{email}}
password: Trackinv123!
HTTP 200
[Asserts]
header "HX-Redirect" == "/dashboard"

# 13. Cerrar sesion autenticada
POST {{host}}/auth/logout
HTTP 303
[Asserts]
header "Location" == "/"
