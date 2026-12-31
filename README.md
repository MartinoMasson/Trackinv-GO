
# Carrito 

Este proyecto implementa un **Carrito de Compras** utilizando **Go (Golang)** junto con SQL y recursos estáticos.  
El objetivo es gestionar productos, usuarios y operaciones de compra, integrando frontend y backend de forma sencilla.

---

## Estructura del Proyecto

```
internal/
├── auth/
├── config/
├── handlers/
│   └── market_handler.go
│
├── services/
│   └── market_service.go
│
├── marketdata/
│   ├── provider.go
│   ├── models.go
│   │
│   ├── finnhub/
│   │   └── client.go
│   │
│   ├── alphavantage/
│   │   └── client.go
│   │
│   └── yahoo/
│       └── client.go
│
└── views/
```

---

##  Ejecución del Proyecto

1. **Clonar el repositorio:**
   git clone https://github.com/IlariTomas/Carrito
   cd Carrito
   

2. **Ejecutar el servidor:**
   make full-reset -- correr el servidor creando archivos templ y sqlc  
   make down       -- detiene los contenedores  
   - En caso de ser la primera ejecucion ejecutar el comando make setup para instalar templ y sqlc

3. **Abrir en el navegador:**  
   Acceder a [http://localhost:8080](http://localhost:8080)

---

##  Dominio de la Aplicación

El sistema desarrollado corresponde a un **Carrito de Compras**, cuyo dominio incluye:  

- **Productos:** artículos disponibles para la compra.  
- **Usuarios:** clientes que interactúan con el sistema.  
- **Carrito:** donde los usuarios agregan productos antes de confirmar la compra.  
- **Persistencia en Base de Datos:** utilizando **sqlc** para generar código Go desde SQL.  
- **Frontend simple:** con HTML, CSS , integrando HTMX para la interacción con el usuario.  
- **Backend en Go:** que gestiona peticiones HTTP y conexión con la base de datos.

---

## Aclaracion de implementacion: Entorno de Ejecución con Docker

Para asegurar la portabilidad y consistencia del proyecto, todo el entorno está gestionado por Docker Compose, el cual levanta los siguientes servicios:

api: Un contenedor con Go que compila y ejecuta la API REST.

db: Un contenedor con Postgres que sirve como base de datos.

Decidimos implentarlo de esta manera ya que garantiza que todos los desarrolladores utilicen exactamente las mismas versiones y configuraciones de software, eliminando la necesidad de instalar dependencias globalmente.

----

##  Requisitos

Instalar docker compose
Aclaracion: docker compose o docker-compose (CON GUION) segun la version de docker Compose instalada. 
          - en caso de tener la version CON GUION modificar en el makefile para poder ejecutar.

Martino Masson

Repositorio: [GitHub - Carrito](https://github.com/IlariTomas/Carrito)

