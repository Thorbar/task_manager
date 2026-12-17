# Task Manager 2.0

Gestor de tareas personal con **SvelteKit + Svelte 5 + TypeScript**, una API REST en **Go 1.24** y **MySQL**. Interfaz renovada y responsive; incluye español, catalán, inglés y japonés.

## Qué puedes hacer

- Crear una cuenta e iniciar sesión.
- Crear, modificar, completar y eliminar tus tareas.
- Consultar el total de tareas, pendientes, completadas y porcentaje de progreso.
- Buscar por título o descripción, filtrar por estado y ordenar por fecha o título.
- Consultar y modificar nombre y apellidos de tu perfil.
- Solicitar un enlace de recuperación de contraseña si has configurado el correo SMTP.
- Cambiar de idioma; la preferencia se conserva al recargar la página.

## Arranque recomendado: Windows + Docker Desktop

Descomprime el ZIP en una carpeta nueva. Abre esa carpeta en Visual Studio Code y ejecuta estos comandos en la terminal de PowerShell (en la raíz, donde está `docker-compose.yml`):

```powershell
Copy-Item .env.example .env
notepad .env
```

Cambia las contraseñas de MySQL y el secreto JWT del ejemplo. Un ejemplo de cómo generar un secreto aleatorio desde PowerShell:

```powershell
[guid]::NewGuid().ToString("N") + [guid]::NewGuid().ToString("N")
```

Pega el resultado en `JWT_SECRET`, guarda y cierra el archivo. Con Docker Desktop iniciado:

```powershell
docker compose up --build -d --wait
docker compose ps
```

Abre **http://localhost:5173**. Registra tu propia cuenta: no hay contraseñas ni usuarios de demostración incluidos. La base de datos se inicializa automáticamente al crear el volumen por primera vez.

- Frontend: http://localhost:5173
- API y comprobación de estado: http://localhost:8080/health
- MySQL para desarrollo: localhost:3306 (solo accesible en la máquina local).

Comandos útiles:

```powershell
docker compose logs -f
docker compose stop
docker compose start
docker compose down
```

También puedes ejecutar `./start.ps1` desde PowerShell o `./start.sh` desde Git Bash después de crear `.env`. No es necesario instalar Go ni Node.js localmente si utilizas Docker. No ejecutes `docker compose down -v` si quieres conservar tus datos: borra el volumen de MySQL.

## Si ya tienes la versión anterior

El ZIP contiene código y esquema, no un volcado de tu base de datos. No modifica ni borra tu proyecto original.

1. Guarda una copia de seguridad SQL de tus datos y del ZIP original. Si usas Docker, revisa qué volumen utiliza el proyecto antiguo.
2. Mantén las mismas credenciales de la base de datos en tu nuevo `.env` si vas a reutilizar un volumen. Cambiar las variables de MySQL no cambia automáticamente las contraseñas de un volumen existente.
3. Comprueba en tu base de datos que no existen nombres de usuario o correos duplicados. Si los hay, resuélvelos antes de migrar.
4. Si reutilizas un esquema v1, revisa y ejecuta **una sola vez** `migrations/001_existing_database.sql` sobre la base de datos existente, después de la copia de seguridad. Amplía el correo a 254 caracteres y añade índices únicos y de tareas. No lo ejecutes sobre una base de datos v2 recién creada.
5. Se invalidan los enlaces de recuperación antiguos y deberás iniciar sesión nuevamente si cambias el secreto JWT.

El Compose usa MySQL 8.4 (LTS). Si tu volumen actual usa otra versión, comprueba la compatibilidad de actualización antes de abrirlo con la imagen nueva. Puedes conservar tu imagen original mientras haces una migración controlada.

## Desarrollo sin Docker para frontend y backend

Necesitas Node.js 22 LTS, npm, Go 1.24.4 o compatible y un servidor MySQL. Puedes usar Docker solo para la base de datos, con el `.env` de la raíz configurado:

```powershell
docker compose up -d --wait mysql
```

Si utilizas un MySQL instalado en Windows, crea una base de datos `task_manager`, un usuario con permisos sobre ella y ejecuta `init.sql` dentro de esa base de datos.

**Terminal 1 (Go):**

```powershell
cd backend-go
Copy-Item .env.example .env
notepad .env
go mod download
go run ./cmd
```

Configura `DB_USER`, `DB_PASSWORD`, `DB_NAME` y `JWT_SECRET` antes de iniciar. Usa las credenciales de tu MySQL. Puedes especificar variables de entorno en lugar del archivo `.env`.

**Terminal 2 (SvelteKit):** desde la raíz del proyecto:

```powershell
cd frontend-svelte
Copy-Item .env.example .env
npm ci
npm run dev
```

`API_TARGET` es la dirección privada del backend; por defecto `http://127.0.0.1:8080`. La interfaz utiliza rutas relativas `/api` y SvelteKit reenvía las peticiones a Go. No necesitas configurar CORS para el tráfico normal del navegador.

### Compilar y probar

```powershell
# Dentro de frontend-svelte
npm ci
npm run check
npm run build
npm run preview
```

Para ejecutar el servidor Node compilado fuera de Docker (Node 22):

```powershell
$env:PORT = "5173"
node --env-file=.env build
```

En una terminal distinta:

```powershell
# Dentro de backend-go
go test ./...
go vet ./...
go build -o server.exe ./cmd
```

Los tests de Go usan SQLite en memoria para comprobar lógica y rutas sin arrancar MySQL. La aplicación normal usa exclusivamente MySQL.

## Recuperación de contraseña

Opcional. En `.env` de la raíz (Docker) o `backend-go/.env` (desarrollo local):

| Variable | Descripción |
|---|---|
| SMTP_HOST | Servidor SMTP con STARTTLS; por defecto smtp.gmail.com |
| SMTP_PORT | Puerto STARTTLS, por defecto 587 |
| SMTP_USER | Dirección de correo remitente |
| SMTP_PASSWORD | Contraseña de aplicación o credencial SMTP |
| FRONTEND_URL | URL pública del frontend, incluida en el enlace |

Si usas Gmail, configura una contraseña de aplicación según los requisitos de tu cuenta. No introduzcas tu contraseña habitual. Si no hay credenciales SMTP, la recuperación indica que el servicio no está configurado; el resto de funciones sigue disponible. El token dura 15 minutos, se almacena como hash SHA-256 y solo puede usarse una vez. Por privacidad, se muestra la misma respuesta para direcciones registradas y no registradas.

## Estructura

```text
task-manager/
├── backend-go/
│   ├── cmd/                 # HTTP router, arranque y pruebas de la API
│   ├── config/              # Configuración por entorno
│   ├── db/                  # Conexión MySQL
│   ├── internal/auth/       # Autenticación JWT y middleware
│   ├── internal/httpx/      # Respuestas y validación JSON
│   ├── internal/task/       # CRUD de tareas
│   ├── internal/user/       # Acceso, registro, perfil y recuperación
│   └── models/              # Tipos compartidos
├── frontend-svelte/
│   ├── src/lib/components/  # Formularios de acceso reutilizables
│   ├── src/lib/i18n/        # Diccionarios y selector de idioma
│   ├── src/lib/utils/       # Cliente API y sesión
│   ├── src/routes/          # Páginas y proxy /api
│   └── src/app.css          # Diseño y estilos compartidos
├── migrations/              # Migración opcional del esquema original
├── init.sql
├── docker-compose.yml
├── start.ps1
├── start.sh
└── CHANGELOG.md
```

## API REST

Todas las respuestas de error de la API utilizan JSON con una clave `error` que el frontend traduce. Los endpoints protegidos requieren la cabecera `Authorization: Bearer <token>`.

| Método | Ruta | Autenticación |
|---|---|---|
| GET | /health | No |
| POST | /api/register | No |
| POST | /api/login | No |
| POST | /api/forgot-password | No |
| POST | /api/reset-password | No |
| GET | /api/tasks | Sí |
| POST | /api/tasks | Sí |
| PUT | /api/tasks/{id} | Sí |
| DELETE | /api/tasks/{id} | Sí |
| GET | /api/user | Sí |
| PUT | /api/user | Sí |

Las rutas directas antiguas de autenticación y creación/actualización de tareas se conservan como alias en Go; el frontend utiliza la API nueva. El contrato de error cambió a códigos traducibles y las actualizaciones devuelven el recurso actualizado.

## Seguridad y alcance

- Se excluyen secretos, historial Git, dependencias instaladas y artefactos generados del ZIP. **La versión original incluía credenciales; cámbialas si eran reales y no publiques el historial antiguo que las contenga.**
- JWT con algoritmo HS256 explícito y caducidad de 24 horas. Las contraseñas se hashean con bcrypt. El usuario autenticado se obtiene del middleware, no del cuerpo de la petición.
- Se conserva el mecanismo original de sesión en almacenamiento local; para una exposición pública se recomienda adoptar cookies HttpOnly/SameSite, rate limiting, HTTPS y una estrategia de revocación, además de supervisión de SMTP y backups.
- Los ejemplos de configuración son de desarrollo; no se deben utilizar sus contraseñas de ejemplo en producción. El backend y MySQL están vinculados a localhost en Compose, y el frontend se expone en 5173.
