# Cambios · Versión 2.0

## Interfaz
- Nueva identidad visual, pantalla de bienvenida y panel de trabajo responsive.
- Resumen dinámico de progreso, búsqueda, filtros y ordenación.
- Formularios de tarea con edición en diálogo y confirmación de borrado.
- Cambio de estado directo, mensajes de error y éxito, estados vacíos y de carga.
- Perfil editable y navegación integrada.
- Cuatro idiomas conservados y selección persistente; se sustituye el aviso de cookies bloqueante por una explicación del almacenamiento local que realmente se utiliza.

## Frontend
- Conserva SvelteKit, Svelte 5 y TypeScript. Reemplaza el CSS/Tailwind duplicado y las dependencias Tailwind incompatibles por CSS compartido, sin dependencias de interfaz.
- Un solo componente para acceso, registro y recuperación; cliente API centralizado.
- Tipos de tarea y estado, lógica reactiva local, eliminación de stores/componente API duplicados.
- Diccionarios cargados directamente, sin dependencia externa i18n.
- Adapter Node para generar un servidor de producción; proxy API del mismo origen.

## Backend
- Rutas explícitas por método y recurso, middleware único JWT, JSON consistente.
- Validación de campos, límites de tamaño y contexto en consultas SQL.
- Lista vacía [] en lugar de null; actualización y eliminación acotadas al propietario.
- Recuperación de contraseña por correo opcional, con token aleatorio, digest y consumo atómico.
- Conexión MySQL configurada y con límites, cierre ordenado del servidor y comprobación de salud de la base de datos.
- Tests corregidos y ampliados para rutas, usuario, autenticación, aislamiento y recuperación.

## Configuración
- Docker Compose inicia el esquema automáticamente para instalaciones nuevas y utiliza imágenes multietapa; frontend servido mediante Node.
- Plantillas de entorno sin credenciales reales, archivos .gitignore y .dockerignore corregidos.
- Scripts Bash y PowerShell sencillos; instrucciones de migración que preservan datos existentes.

## Verificación
- Svelte: comprobación de tipos y compilación de producción.
- Go 1.24.4: tests de todos los paquetes, go vet y compilación.
- Pruebas API de extremo a extremo usando el servidor Node compilado, Go y SQLite en memoria.
- MySQL real, Docker Compose completo y SMTP real no se han ejecutado en el entorno de revisión; necesitan validación local y credenciales propias.
- Navegador Chromium: registro, inicio de sesión, creación, edición, cambio de estado, búsqueda, eliminación, edición de perfil, cambio de idioma persistente y cierre de sesión; comprobación de escritorio y anchura móvil de 390 px.
