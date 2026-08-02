# SIG-CLINICA Backend

API REST en Go para el Sistema de Información Gerencial de la Clínica San Rafael (proyecto académico UTM, Gestión de Calidad en TI). Arquitectura en capas (handlers → services → repositories → models), usando Gin, GORM y Oracle.

## Estructura

```
backend/
├── cmd/
│   ├── server/main.go         # punto de entrada de la API
│   ├── migrate/main.go        # AutoMigrate + creación de FKs sobre los modelos registrados
│   └── seed/main.go           # crea el catálogo de roles y el usuario admin inicial
├── internal/
│   ├── config/                # carga de .env, conexión a Oracle (GORM) y FKs explícitas
│   ├── models/                # entidades del modelo E-R (16 tablas, ver abajo)
│   ├── dto/                   # structs de entrada/salida de la API
│   ├── repositories/          # acceso a datos
│   ├── services/               # lógica de negocio
│   ├── handlers/               # controladores HTTP (Gin)
│   ├── middleware/             # CORS, auth JWT, RBAC
│   └── utils/                  # helpers (JWT, TOTP/MFA, hashing, respuestas HTTP, params)
├── pkg/                        # código reutilizable fuera de este módulo (vacío por ahora)
├── .env
├── go.mod
└── README.md
```

**Los 5 módulos del modelo de datos están completos**: Seguridad y Accesos, Definición Analítica, Transaccional Analítico (hechos + generador sintético), Alertas Gerenciales y Reportes Ejecutivos. Frontend previsto: Angular (no vive en este repo — este directorio quedó como subcarpeta `backend/` para dejar espacio a un futuro `frontend/` en la raíz del proyecto).

## Modelo de datos

Basado en dos documentos fuente: el modelo E-R dedicado (`SIG-CLINICA-Modelo E-R.pdf`) y el documento académico formal del proyecto (`Proyecto Equipo 5.pdf`, UTM). Los datos de los sistemas transaccionales reales (MediSoft, Fenix, LIS) no están disponibles: el propio backend genera datos sintéticos en memoria y los inyecta en `HISTORIAL_KPI`, sin tablas de staging/ETL clásicas.

| Módulo | Tablas | Estado |
|--------|--------|--------|
| Seguridad y Accesos | `USUARIO`, `ROL`, `USUARIO_ROL`, `SESION` | ✅ API completa |
| Definición Analítica (dimensiones) | `FUENTE_DATOS`, `AREA`, `CATEGORIA_KPI`, `KPI`, `KPI_PERMISO_ROL` | ✅ API completa |
| — `META_PERIODICA` | `META_PERIODICA` | ✅ API completa (entidad inferida, ver nota abajo) |
| Transaccional Analítico (hechos) | `HISTORIAL_KPI` | ✅ API completa + generador sintético |
| Alertas Gerenciales | `CONFIGURACION_ALERTA`, `ALERTA_SUSCRIPCION`, `ALERTA_GENERADA` | ✅ API completa + motor de evaluación |
| Reportes Ejecutivos | `PLANTILLA_REPORTE`, `REPORTE_GENERADO` | ✅ API completa (ISO 9001: código trazable + hash SHA-256) |
| — Dashboard (fuera del modelo E-R original) | `PREFERENCIA_DASHBOARD` | ✅ API completa (CU-01/CU-02, entidad nueva) |

> ⚠️ **`META_PERIODICA`** se menciona en la matriz de relaciones del PDF de modelo E-R (KPI → META_PERIODICA) pero ningún documento fuente define sus campos. Fueron **inferidos** (`meta_id`, `kpi_id`, `meta_periodo`, `meta_valor`, `meta_fecha_creacion`) y ya tiene API completa (2026-08-02) — ajustar en [internal/models/meta_periodica.go](internal/models/meta_periodica.go) y en el DTO si aparece la definición real.
>
> ⚠️ **`KPI.kpi_frecuencia_calc`** aparece en el diagrama E-R del documento académico sin diccionario de datos que defina sus valores. Dominio inferido como `('DIARIA','SEMANAL','MENSUAL','TRIMESTRAL')` — ajustar si se define distinto.
>
> ⚠️ **`ALERTA_GENERADA` tiene DOS ciclos de vida separados a propósito**, porque los dos documentos fuente describen cosas distintas: `alerta_estado` (`PENDIENTE_ENVIO`/`ENVIADA`/`FALLO_ENVIO`, del PDF de modelo E-R) es sobre si la notificación se envió; `alerta_reconocida`/`alerta_reconocido_por`/`alerta_fecha_reconocimiento`/`alerta_nota_reconocimiento` (agregados para cumplir CU-07 del documento académico) es sobre si un usuario ya vio/reconoció la alerta. No son el mismo concepto — no colapsarlos en un solo campo.
>
> ⚠️ **`REPORTE_GENERADO.rep_codigo` y `.rep_hash_sha256`** no estaban en ningún diagrama E-R — se agregaron para cumplir los requisitos ISO 9001 de M06 del documento académico (código único trazable `RPT-[AÑO]-[MES]-[SECUENCIAL]`, hash SHA-256). Como no hay generador real de PDF/Excel, ambos se calculan sobre un contenido sintético determinístico (no son valores inventados, son cálculos reales sobre ese contenido simulado) — ver sección de Reportes más abajo.

### Convención de nombres de columna

Las columnas siguen la convención de **prefijo por entidad** del diagrama E-R del documento académico formal (`user_id`, `rol_nombre`, `kpi_forma_calc`, etc.), **no** los nombres descriptivos sueltos del PDF de modelo E-R dedicado (`id_usuario`, `nombre_rol`...). Esto es una decisión explícita tomada el 2026-07-20 — si ves código o documentación con el naming viejo, está desactualizado.

Importante: **el contrato JSON de la API no cambió** — los DTOs (`internal/dto/`) siguen usando `id_usuario`, `nombre_rol`, `correo_electronico`, etc., igual que antes. El rename solo tocó la base de datos por dentro (`gorm:"column:..."`, `internal/config/constraints.go`, los `Where`/`Order` de `internal/repositories/`); los nombres de campo Go, los DTOs, los services y los handlers no se tocaron.

Otras convenciones de `internal/models/` (importantes si vas a agregar un modelo nuevo):
- Nombres de **tabla** en mayúsculas vía `TableName()` (ej. `USUARIO`), sin prefijo — el prefijo aplica solo a columnas.
- Tipos Oracle explícitos por campo: `INTEGER`, `NUMBER(19)` para BIGINT, `VARCHAR2(n)`, `NUMBER(p,s)` para DECIMAL, `CLOB` para TEXT/JSON, `BOOLEAN` nativo (soportado porque `FREEPDB1` es Oracle Database Free / 23ai).
- Campos con dominio cerrado llevan `CHECK` con los valores del documento fuente.
- **Toda PK autoincremental necesita el sufijo `GENERATED BY DEFAULT AS IDENTITY` en su `type:`** (ej. `type:INTEGER GENERATED BY DEFAULT AS IDENTITY`) — el driver de Oracle solo agrega ese DDL cuando infiere el tipo automáticamente; con `type:` explícito hay que escribirlo a mano o el INSERT falla con `ORA-01400`.
- **Todo campo `primaryKey` que NO deba autoincrementar necesita `autoIncrement:false` explícito** — sin esto, en una PK compuesta (tablas de intersección) GORM marca ambas columnas como IDENTITY y Oracle rechaza la tabla (`ORA-30669`). Por la misma razón, toda columna FK simple también lleva `autoIncrement:false` — de lo contrario puede heredar el IDENTITY de la PK que referencia.
- **Ningún modelo tiene campos de asociación Go** (`Usuario Usuario gorm:"foreignKey:...;references:..."`) — es deliberado. Declarar ese tipo de campo corrompía el DDL de otras columnas (bug confirmado del driver). Los repositories hacen joins explícitos con SQL crudo en vez de `Preload`.
- Las 19 FKs se crean explícitamente en [internal/config/constraints.go](internal/config/constraints.go) con SQL directo, **no** con la generación automática de FKs de GORM (bug confirmado: falla con `ORA-02270` cuando el nombre de columna FK coincide con el de la PK referenciada). Si agregas un modelo con FK nueva, sumá su entrada al slice `foreignKeys` de ese archivo.
- **`AutoMigrate` agrega `NOT NULL` a una columna existente, pero no lo quita.** Si le sacás `not null` al tag de un campo que ya existía en la tabla, GORM emite `ALTER TABLE ... MODIFY "col" TIPO` sin la cláusula `NULL` explícita, y Oracle deja la restricción vieja intacta. Si necesitás relajar una columna así, hay que correr el `ALTER TABLE "TABLA" MODIFY "columna" NULL` a mano una vez.
- **Bindear un `time.Time` exacto a medianoche UTC contra `<=` en una columna `DATE` puede recortar el propio día límite.** Bug real confirmado el 2026-08-02 en el filtro `hasta` de `HistorialKPIRepository.FindAll`: un registro con `historial_fecha_ref = '2026-08-03 00:00:00'` no matcheaba `WHERE "historial_fecha_ref" <= ?` con `hasta = 2026-08-03T00:00:00Z` — el driver desplaza la hora efectiva que llega a Oracle (probablemente por la zona horaria del proceso), y ese desplazamiento hacia atrás hace que el bound quede *antes* de la medianoche exacta del día límite. Confirmado que el filtro `desde` con `>=` NO tiene el mismo problema (probado con el mismo dato). Fix aplicado: sumar un día al límite superior y comparar con `<` (exclusivo del día siguiente) en vez de `<=` sobre el mismo día — así no importa cuánto se desplace la hora, mientras el desplazamiento sea menor a 24hs. **Si se agrega un filtro `hasta`/`fecha máxima` nuevo en cualquier repository, aplicar el mismo patrón** (`AddDate(0,0,1)` + `<`), no asumir que `<=` con la fecha tal cual funciona.
- **No usar `gorm:"default:..."` en un campo `bool` (u otro tipo) que un cliente de la API pueda necesitar mandar explícitamente en su valor cero.** Bug real, confirmado 2026-08-02: cuando un campo tiene tag `default:`, GORM omite esa columna del `INSERT` si el valor en memoria es el cero de su tipo (`false` para bool) y deja que Oracle aplique el `DEFAULT` — así que `"activo": false` explícito en el body terminaba guardado como `true` en `Area`, `FuenteDatos`, `KPI`, `ConfiguracionAlerta` y `PlantillaReporte`. Fix: se sacó `;default:true` de esos 5 campos (quedó solo `not null`), así el valor que manda el cliente siempre se escribe tal cual. Si un modelo nuevo necesita un booleano con default real, hay que resolverlo en el DTO/service (ej. un `*bool` que distinga "no lo mandaron" de "lo mandaron en false"), no con el tag de GORM.

### Repositories: reglas para evitar `ORA-00904`

Las columnas se crean minúsculas y comilladas (`"rol_id"`). Cualquier condición SQL sin comillas (`.Where("rol_id = ?", id)`, `.Order("rol_id")`) se resuelve en mayúscula por Oracle y no matchea. **Usar siempre `Where` con mapa o struct** (`.Where(map[string]interface{}{"rol_id": id})`), que GORM cita automáticamente. Si hace falta SQL crudo (joins, etc.), citar cada identificador a mano: `` `"USUARIO_ROL"."rol_id"` ``.

## Seguridad

Implementada según la sección 5.2 (ISO/IEC 27001) del documento formal del proyecto:

- **Login en dos pasos con MFA obligatorio (TOTP)**: `POST /auth/login` valida correo+contraseña y devuelve un `pre_auth_token` de 5 minutos, no una sesión. `POST /auth/login/verify-mfa` valida el código TOTP de 6 dígitos contra ese token y recién ahí emite el JWT de sesión. El documento menciona la librería `otplib`, que es de Node/JS — el equivalente real en Go es [`github.com/pquerna/otp`](https://github.com/pquerna/otp), usado aquí.
- **MFA se enrola en el primer login del propio usuario, no al crearlo el admin.** `POST /usuarios` ya NO genera secreto — el usuario queda creado con `USUARIO.user_mfa_confirmado = false`. Mientras no esté confirmado, cada `POST /auth/login` (paso 1) genera un secreto nuevo y lo devuelve como `mfa_otpauth_url` en la respuesta, para que el frontend lo muestre como QR en ese mismo momento. En cuanto `POST /auth/login/verify-mfa` valida el primer código correcto, el MFA queda confirmado (`user_mfa_confirmado = true`) y el secreto se fija — logins siguientes ya no vuelven a mostrar el QR. Decisión tomada así (en vez de generar el secreto al crear el usuario) porque el admin que crea la cuenta no es quien tiene el celular del usuario; con el diseño anterior el QR se mostraba a quien no lo necesitaba y se perdía. Si un usuario pierde el celular antes de confirmar, no queda trabado: cada intento de login sin confirmar genera un secreto nuevo.
- **bcrypt factor de coste 12** (`internal/utils/password.go`), tal como especifica el documento (no el default de la librería, que es 10).
- **JWT de 15 minutos** (`JWT_EXPIRATION_MINUTES`, antes eran 24 horas).
- **RBAC con 4 roles institucionales** (`internal/models/roles_catalog.go`): `Administrador del Sistema`, `Director General`, `Jefe Departamental`, `Analista Financiero`. Hoy solo `Administrador del Sistema` tiene reglas activas — [internal/middleware/rbac_middleware.go](internal/middleware/rbac_middleware.go)::`RequireRole` restringe crear/editar/desactivar usuarios, asignar/revocar roles, y crear/editar/eliminar roles a ese rol; el resto de rutas de lectura quedan abiertas a cualquier usuario autenticado. La autorización granular de los otros 3 roles (lectura por área, filtros financieros) depende de módulos que todavía no existen (KPI, Dashboard) y se añadirá con ellos.

## Stack

- **Framework HTTP**: [Gin](https://github.com/gin-gonic/gin)
- **ORM**: [GORM](https://gorm.io/) + [godoes/gorm-oracle](https://github.com/godoes/gorm-oracle) (driver puro Go sobre `sijms/go-ora`, no requiere Oracle Instant Client)
- **Auth**: JWT ([golang-jwt/jwt](https://github.com/golang-jwt/jwt)) + bcrypt + TOTP ([pquerna/otp](https://github.com/pquerna/otp))
- **Config**: [godotenv](https://github.com/joho/godotenv)

> ⚠️ El propio mantenedor de `godoes/gorm-oracle` indica que no lo recomienda para producción, y en este proyecto se confirmaron varios bugs reales (ver convenciones arriba). Es la opción más práctica hoy para usar GORM con Oracle en Go; si el proyecto crece o vas a producción, evalúa migrar la capa de acceso a datos a `sijms/go-ora` + `database/sql`/`sqlx` con SQL explícito.

## Requisitos

- Go 1.22+
- Acceso a una instancia Oracle (host, puerto, service name, usuario, contraseña)

## Puesta en marcha

```bash
cd backend
# crea .env con tus valores de conexión a Oracle (ver tabla de variables abajo)
go mod tidy             # descarga y resuelve todas las dependencias

go run ./cmd/migrate    # crea/actualiza las 16 tablas y sus FKs
go run ./cmd/seed       # crea el catálogo de roles y el usuario admin inicial
go run ./cmd/server
```

El servidor arranca en `http://localhost:8080` (configurable con `APP_PORT`).

### Migraciones

`go run ./cmd/migrate` ejecuta `AutoMigrate` sobre los modelos registrados en [cmd/migrate/main.go](cmd/migrate/main.go) (en orden de dependencia por FK) y luego `config.ApplyForeignKeys` para crear las 19 llaves foráneas si no existen. Es idempotente: correrlo de nuevo sin cambios no repite nada. Es un comando aparte, no se ejecuta al levantar el servidor — córrelo cada vez que agregues o modifiques un modelo. Nota: agregar una columna `NOT NULL` sin default a una tabla que ya tiene filas falla — en desarrollo, lo más simple es dropear y recrear (hay ejemplos del patrón en el historial de commits).

### Seed inicial

Todas las rutas de gestión requieren JWT y no hay registro público, así que sin un primer usuario no hay forma de entrar. `go run ./cmd/seed`:
1. Crea los 4 roles del catálogo institucional si no existen.
2. Crea un usuario admin (`admin@sigclinica.local` / `Admin123456` por defecto — cambiables con `SEED_ADMIN_EMAIL` / `SEED_ADMIN_PASSWORD`), sin secreto MFA todavía.
3. Le asigna el rol `Administrador del Sistema`.

Es idempotente (no duplica si ya existen). El MFA del admin se configura en su **primer login** (ver sección Seguridad arriba) — `POST /auth/login` con esas credenciales devuelve el `mfa_otpauth_url` para escanear. **Cambia la contraseña del admin después del primer login.**

## Endpoints disponibles

| Método | Ruta                          | Auth | Descripción                          |
|--------|-------------------------------|------|----------------------------------------|
| GET    | `/health`                      | No   | Chequeo de salud                       |
| POST   | `/api/v1/auth/login`           | No   | Paso 1: valida contraseña, devuelve `pre_auth_token` (+ `mfa_otpauth_url` si el MFA no está confirmado todavía) |
| POST   | `/api/v1/auth/login/verify-mfa`| No   | Paso 2: valida código TOTP, devuelve JWT de sesión |
| POST   | `/api/v1/auth/logout`          | Sí   | Cierra la sesión actual                |
| GET    | `/api/v1/usuarios/me`          | Sí   | Perfil del usuario autenticado         |
| GET    | `/api/v1/usuarios`             | Sí   | Listar usuarios                        |
| GET    | `/api/v1/usuarios/:id`         | Sí   | Obtener usuario por id                 |
| GET    | `/api/v1/usuarios/:id/roles`   | Sí   | Listar roles de un usuario             |
| GET    | `/api/v1/roles`                | Sí   | Listar roles                           |
| GET    | `/api/v1/roles/:id`            | Sí   | Obtener rol por id                     |
| POST   | `/api/v1/usuarios`             | Admin | Crear usuario (sin MFA todavía — se enrola en su primer login) |
| PUT    | `/api/v1/usuarios/:id`         | Admin | Actualizar datos del usuario           |
| PATCH  | `/api/v1/usuarios/:id/activo`  | Admin | Activar/desactivar usuario             |
| POST   | `/api/v1/usuarios/:id/roles`   | Admin | Asignar rol a un usuario               |
| DELETE | `/api/v1/usuarios/:id/roles/:idRol` | Admin | Revocar rol de un usuario         |
| POST   | `/api/v1/roles`                | Admin | Crear rol                              |
| PUT    | `/api/v1/roles/:id`            | Admin | Actualizar rol                         |
| DELETE | `/api/v1/roles/:id`            | Admin | Eliminar rol                           |
| GET    | `/api/v1/areas`                | Sí   | Listar áreas                           |
| GET    | `/api/v1/areas/:id`            | Sí   | Obtener área por id                    |
| POST   | `/api/v1/areas`                | Admin | Crear área                             |
| PUT    | `/api/v1/areas/:id`            | Admin | Actualizar área                        |
| DELETE | `/api/v1/areas/:id`            | Admin | Eliminar área                          |
| GET    | `/api/v1/categorias-kpi`       | Sí   | Listar categorías de KPI               |
| GET    | `/api/v1/categorias-kpi/:id`   | Sí   | Obtener categoría por id               |
| POST   | `/api/v1/categorias-kpi`       | Admin | Crear categoría de KPI                 |
| PUT    | `/api/v1/categorias-kpi/:id`   | Admin | Actualizar categoría de KPI            |
| DELETE | `/api/v1/categorias-kpi/:id`   | Admin | Eliminar categoría de KPI               |
| GET    | `/api/v1/fuentes-datos`        | Sí   | Listar fuentes de datos                |
| GET    | `/api/v1/fuentes-datos/:id`    | Sí   | Obtener fuente de datos por id         |
| POST   | `/api/v1/fuentes-datos`        | Admin | Crear fuente de datos                  |
| PUT    | `/api/v1/fuentes-datos/:id`    | Admin | Actualizar fuente de datos             |
| DELETE | `/api/v1/fuentes-datos/:id`    | Admin | Eliminar fuente de datos               |
| GET    | `/api/v1/kpis`                 | Sí   | Listar KPIs                            |
| GET    | `/api/v1/kpis/:id`             | Sí   | Obtener KPI por id                     |
| GET    | `/api/v1/kpis/:id/permisos`    | Sí   | Listar permisos por rol de un KPI      |
| GET    | `/api/v1/kpis/:id/ficha`       | Sí   | Ficha completa del KPI: datos base + metas + tendencia (`?ultimos=`, default 12) + responsable (CU-03) |
| GET    | `/api/v1/kpis/:id/exportar-historial` | Sí | Exporta el historial del KPI a CSV (`?desde=&hasta=` opcionales). Requiere `KPI_PERMISO_ROL.puede_exportar` si no sos Admin (CU-11) |
| POST   | `/api/v1/kpis`                 | Admin | Crear KPI                              |
| PUT    | `/api/v1/kpis/:id`             | Admin | Actualizar KPI                         |
| DELETE | `/api/v1/kpis/:id`             | Admin | Eliminar KPI                           |
| PUT    | `/api/v1/kpis/:id/permisos/:idRol` | Admin | Asignar/actualizar permiso de un rol sobre un KPI (upsert) |
| DELETE | `/api/v1/kpis/:id/permisos/:idRol` | Admin | Revocar permiso de un rol sobre un KPI |
| GET    | `/api/v1/metas-periodicas`     | Sí   | Listar metas periódicas (filtro opcional `?id_kpi=`) |
| GET    | `/api/v1/metas-periodicas/:id` | Sí   | Obtener una meta periódica por id      |
| POST   | `/api/v1/metas-periodicas`     | Admin | Crear meta periódica                   |
| PUT    | `/api/v1/metas-periodicas/:id` | Admin | Actualizar meta periódica               |
| DELETE | `/api/v1/metas-periodicas/:id` | Admin | Eliminar meta periódica                 |
| GET    | `/api/v1/historial-kpi`         | Sí   | Listar historial de KPI (filtros opcionales `?id_kpi=`, `?desde=`, `?hasta=`, formato `YYYY-MM-DD`) |
| GET    | `/api/v1/historial-kpi/:id`     | Sí   | Obtener un registro de historial por id |
| POST   | `/api/v1/historial-kpi`         | Admin | Crear un registro de historial manual |
| DELETE | `/api/v1/historial-kpi/:id`     | Admin | Eliminar un registro de historial |
| POST   | `/api/v1/historial-kpi/generar-sintetico` | Admin | Generador ETL sintético: crea un registro por periodo (según `frecuencia_calculo` del KPI) entre `fecha_desde` y `fecha_hasta`, con valor aleatorio en `[valor_min, valor_max]` |
| GET    | `/api/v1/configuraciones-alerta`      | Sí   | Listar configuraciones de alerta |
| GET    | `/api/v1/configuraciones-alerta/:id`  | Sí   | Obtener una configuración por id |
| POST   | `/api/v1/configuraciones-alerta`      | Admin | Crear configuración de alerta (umbral por KPI) |
| PUT    | `/api/v1/configuraciones-alerta/:id`  | Admin | Actualizar configuración de alerta |
| DELETE | `/api/v1/configuraciones-alerta/:id`  | Admin | Eliminar configuración de alerta (409 si ya generó alertas) |
| POST   | `/api/v1/configuraciones-alerta/:id/suscripciones`   | Sí   | Suscribirse (a sí mismo) a una configuración de alerta, idempotente |
| DELETE | `/api/v1/configuraciones-alerta/:id/suscripciones`   | Sí   | Desuscribirse (a sí mismo) de una configuración de alerta |
| GET    | `/api/v1/configuraciones-alerta/:id/suscripciones`   | Admin | Listar quién está suscrito a una configuración |
| GET    | `/api/v1/usuarios/me/suscripciones-alerta`           | Sí   | Listar las propias suscripciones a alertas |
| GET    | `/api/v1/alertas`                     | Sí   | Listar alertas generadas (filtros opcionales `?config_alerta_id=`, `?reconocida=true\|false`, `?mias=true` — solo alertas de configuraciones a las que estoy suscrito) |
| GET    | `/api/v1/alertas/:id`                 | Sí   | Obtener una alerta por id |
| PATCH  | `/api/v1/alertas/:id/reconocer`       | Sí   | Reconocer una alerta (CU-07): marca `alerta_reconocida=true` con actor/timestamp/nota |
| POST   | `/api/v1/alertas/evaluar`             | Admin | Motor de alertas: evalúa cada configuración activa contra el último valor de `HISTORIAL_KPI` del KPI correspondiente y genera las alertas que corresponda |
| GET    | `/api/v1/plantillas-reporte`          | Sí   | Listar plantillas de reporte |
| GET    | `/api/v1/plantillas-reporte/:id`      | Sí   | Obtener una plantilla por id |
| POST   | `/api/v1/plantillas-reporte`          | Admin | Crear plantilla de reporte |
| PUT    | `/api/v1/plantillas-reporte/:id`      | Admin | Actualizar plantilla de reporte |
| DELETE | `/api/v1/plantillas-reporte/:id`      | Admin | Eliminar plantilla de reporte (409 si ya tiene reportes generados) |
| GET    | `/api/v1/reportes`                    | Sí   | Listar reportes generados (filtros opcionales `?id_plantilla=`, `?id_usuario=`) |
| GET    | `/api/v1/reportes/:id`                | Sí   | Obtener un reporte por id |
| POST   | `/api/v1/reportes`                    | Sí   | Generar un reporte a partir de una plantilla activa |
| GET    | `/api/v1/dashboard`                   | Sí   | Panel consolidado (CU-01): KPIs visibles con último valor, meta vigente y semáforo. `?id_categoria=` opcional filtra por categoría — es cómo se resuelve CU-08 (monitoreo financiero) |
| GET    | `/api/v1/usuarios/me/preferencias-dashboard` | Sí | Obtener las preferencias de dashboard guardadas (CU-02). `404` si nunca se guardó nada |
| PUT    | `/api/v1/usuarios/me/preferencias-dashboard` | Sí | Guardar (upsert) las preferencias de dashboard propias |

"Admin" = autenticado **y** con el rol `Administrador del Sistema`.

Notas de este módulo:
- `POST/PUT /areas` y `POST/PUT /kpis` validan que las FKs referenciadas existan (`id_responsable`, `id_area`, `id_categoria`, `id_fuente`) y devuelven `400` con `"uno de los datos referenciados no existe"` en vez de dejar pasar el error crudo de Oracle (`ORA-02291`).
- `KPI.frecuencia_calculo` se valida en el DTO (`oneof=DIARIA SEMANAL MENSUAL TRIMESTRAL`), no solo en el `CHECK` de la base de datos — un valor inválido da `400` con mensaje del validador de Gin, no un error de base de datos.
- **`GET /kpis/:id/ficha`** (CU-03 completo) reutiliza la misma verificación de `KPI_PERMISO_ROL.puede_ver` que `GET /kpis/:id` (no la duplica — llama internamente a `KPIService.FindByID`), así que un rol sin permiso recibe el mismo `403` acá también. El responsable se resuelve `KPI.id_area → AREA.responsable_id → USUARIO`; si el área o el usuario no existen (no debería pasar por las FKs, pero el código lo tolera), `responsable` viene `null` en vez de romper toda la respuesta. La tendencia usa `HistorialKPIRepository.FindUltimos` (mismo método del motor de alertas), tope de 60 registros vía `?ultimos=` para no convertir este endpoint en un dump completo del historial — para eso ya está `GET /historial-kpi` con filtros de fecha.
- **`GET /kpis` y `GET /kpis/:id` respetan `KPI_PERMISO_ROL.puede_ver` (CU-03 del documento de casos de uso)**: `Administrador del Sistema` ve todos los KPIs sin excepción; cualquier otro rol solo ve los KPIs donde algún rol suyo tiene `puede_ver=true` (`GET /kpis/:id` de uno no visible da `403`, no `404` — el KPI existe, solo no tiene permiso). **Deny-by-default**: si el Admin no le otorga explícitamente el permiso a un rol sobre un KPI (`PUT /kpis/:id/permisos/:idRol`), ese rol no ve ningún KPI. Antes de este cambio (2026-08-02) cualquier autenticado veía todos los KPIs sin restricción — si algo del frontend dependía de eso, hay que revisarlo.
- `AREA`, `CATEGORIA_KPI` y `FUENTE_DATOS` no tienen restricción `UNIQUE` de nombre en la base de datos (a diferencia de `USUARIO.correo` y `ROL.nombre_rol`), así que no hay validación de "nombre duplicado" para ellas — puede haber dos áreas con el mismo nombre.
- El generador sintético (`POST /historial-kpi/generar-sintetico`) es el "ETL" del proyecto: como los sistemas transaccionales reales de la clínica (MediSoft, Fenix, LIS) no están disponibles, el propio backend genera los valores. Pasa por `frecuencia_calculo` del KPI para saber el paso entre periodos (diario/semanal/mensual/trimestral) y limita a 5000 registros por llamada para evitar cargas accidentales por un rango de fechas mal puesto.
- **`POST /alertas/evaluar`** es el motor de alertas: no hay scheduler/cron en este backend (es solo una API REST), así que la evaluación se dispara manualmente, igual que el generador sintético. Para cada `CONFIGURACION_ALERTA` activa, toma el último valor de `HISTORIAL_KPI` del KPI correspondiente (y el anterior, si el umbral es `VARIACION_PORCENTUAL`) y genera una `ALERTA_GENERADA` si se cruza el umbral. Es idempotente: no vuelve a generar una alerta para el mismo par (configuración, registro de historial) si ya existe una.
- `ALERTA_GENERADA` no tiene endpoint `DELETE` — es intencional, es un repositorio histórico/de auditoría (como el resto de módulos "hechos" del sistema), no una tabla de gestión.
- Borrar un `HISTORIAL_KPI` o una `CONFIGURACION_ALERTA` que ya generó alguna alerta devuelve `409` (`"no se puede eliminar: tiene registros que dependen de él"`) en vez del error crudo de Oracle (`ORA-02292`). Lo mismo aplica a `PLANTILLA_REPORTE` con reportes generados.
- **`POST /reportes`** simula la generación de un documento: no hay motor real de PDF/Excel, así que arma un contenido de texto (no un PDF de verdad) y calcula **de verdad** el tamaño en bytes y el hash SHA-256 de ese contenido — no son números inventados. **Desde el 2026-08-02 (CU-09) ese contenido consolida datos reales**: por cada KPI visible del usuario que genera el reporte (mismo criterio de `KPI_PERMISO_ROL.puede_ver` que `GET /kpis`), resume su `HISTORIAL_KPI` dentro del periodo pedido (cantidad de registros, promedio, mínimo, máximo) y cuenta cuántas `ALERTA_GENERADA` de ese KPI se generaron en ese mismo periodo — antes era un string fijo con solo metadatos (plantilla/periodo/usuario/timestamp), ahora el hash cambia si cambian los datos reales del periodo, no solo si cambian los parámetros de la request. Asigna un `rep_codigo` único con el formato ISO 9001 del documento (`RPT-[AÑO]-[MES]-[SECUENCIAL]`, secuencial reiniciado cada mes calendario). Si la plantilla tiene `formato_salida: "AMBOS"`, el body de la request debe indicar `"formato": "PDF"` o `"EXCEL"` (400 si falta o si no coincide con el formato fijo de una plantilla que no es `AMBOS`). `400` también si la plantilla existe pero está `activo: false`.
- `REPORTE_GENERADO` no tiene endpoint `DELETE`, igual que `ALERTA_GENERADA` — es histórico, y el requisito ISO 9001 de retención mínima de 5 años refuerza que no debería ser borrable desde la API.
- **`GET /dashboard`** (CU-01) reutiliza `KPIService.FindAll` para la lista base, así que respeta `KPI_PERMISO_ROL.puede_ver` igual que `GET /kpis` — un rol sin KPIs visibles recibe un dashboard vacío, no un error. El **semáforo** (`CRITICO`/`VIGILADO`/`SIN_ALERTAS_CONFIGURADAS`) es una regla **inferida** (ningún documento fuente la define): se apoya en el motor de alertas ya existente — `CRITICO` si el KPI tiene alguna `ALERTA_GENERADA` sin reconocer, `VIGILADO` si tiene una `CONFIGURACION_ALERTA` activa pero sin alertas pendientes, `SIN_ALERTAS_CONFIGURADAS` si no hay ninguna configuración para ese KPI. No implementa filtrado por periodo (CU-10) — siempre muestra el último valor conocido; para series históricas está `GET /kpis/:id/ficha` o `GET /historial-kpi`.
- **`PREFERENCIA_DASHBOARD`** (CU-02) es una entidad nueva, fuera de las 16 del modelo E-R original — una fila por usuario (`UNIQUE` en `user_id`), con un campo `pref_json` (`CLOB`) que es un blob opaco: el backend no valida ni interpreta su estructura interna, solo lo persiste. `PUT` es upsert (crea si no existe, actualiza si ya había). Siempre opera sobre el usuario del JWT — no existe forma de leer o escribir las preferencias de otro usuario.
- **`GET /kpis/:id/exportar-historial`** (CU-11) genera un CSV real (con BOM UTF-8 para que Excel abra bien los acentos) del historial del KPI, respetando `?desde=&hasta=` igual que `GET /historial-kpi`. El permiso es **independiente** de `puede_ver`: `Administrador del Sistema` siempre puede exportar; cualquier otro rol necesita `KPI_PERMISO_ROL.puede_exportar=true` explícito para ese KPI puntual — tener `puede_ver=true` no alcanza. `403` si no tiene el permiso, `404` si el KPI no existe.

## Variables de entorno (`.env`)

| Variable               | Descripción                              |
|-------------------------|-------------------------------------------|
| `APP_NAME`                | Nombre de la aplicación                   |
| `APP_ENV`                  | `development` o `production` (determina el modo de Gin) |
| `APP_PORT`                 | Puerto del servidor HTTP                  |
| `DB_HOST` / `DB_PORT`     | Host y puerto del listener de Oracle      |
| `DB_SERVICE`               | Service name (o SID) de la base de datos |
| `DB_USER` / `DB_PASSWORD`  | Credenciales de conexión                  |
| `JWT_SECRET`                | Secreto para firmar los tokens JWT       |
| `JWT_EXPIRATION_MINUTES`    | Minutos de validez del token de sesión (15 por defecto) |
| `SEED_ADMIN_EMAIL` / `SEED_ADMIN_PASSWORD` | Credenciales del admin inicial (opcional, solo para `cmd/seed`) |

## Próximos pasos sugeridos

Los 5 módulos del modelo de datos de 16 entidades ya tienen API completa. El 2026-08-02 se cruzó el backend contra el documento **"Casos de Uso" (CU-01 a CU-11)** — más detallado que el resto de la spec académica — y quedó un roadmap concreto de lo que falta, con las decisiones de alcance ya tomadas con el usuario:

- **Fase A (hecha, 2026-08-02)**: `GET /kpis`/`GET /kpis/:id` respetan `KPI_PERMISO_ROL.puede_ver` (CU-03); `GET /alertas?mias=true` filtra por suscripción (CU-07).
- **Fase B (hecha, 2026-08-02)**: API de `META_PERIODICA` + `GET /kpis/:id/ficha` (CU-03 completo, ver sección de KPIs).
- **Fase C (hecha, 2026-08-02)**: `GET /dashboard` (CU-01) + `GET`/`PUT /usuarios/me/preferencias-dashboard` (CU-02, tabla nueva `PREFERENCIA_DASHBOARD`). Ver sección propia más abajo.
- **Fase D (hecha, 2026-08-02)**: `GET /kpis/:id/exportar-historial` (CU-11) — CSV real gateado por `KPI_PERMISO_ROL.puede_exportar`. De paso corrigió un bug real del driver en el filtro `hasta` de fechas. Ver secciones propias más abajo.
- **Fase E (hecha, 2026-08-02)**: CU-08 vía `GET /dashboard?id_categoria=` (sin entidades nuevas). CU-09: `POST /reportes` consolida datos reales del periodo en vez del placeholder sintético. Ver secciones propias más abajo. **Con esto se cierra el análisis de Casos de Uso (CU-01 a CU-11) — las 5 fases (A-E) completas.**
- No hay ningún mecanismo de envío real de notificaciones (email/push) para las alertas — `alerta_estado` queda siempre en `PENDIENTE_ENVIO` porque no existe ese canal. Fuera de alcance salvo que se pida explícitamente.
- Repasar los 5 modelos con campo `Activo` (`Area`, `FuenteDatos`, `KPI`, `ConfiguracionAlerta`, `PlantillaReporte`) si se agregan tests automatizados — son los que tenían el bug de `default:true` corregido el 2026-08-02, buen lugar para un test de regresión (`POST` con `"activo": false` y verificar que se guarda así).
- Añadir tests (`*_test.go`) para services y handlers con `testify` + `sqlmock`/una Oracle de pruebas.
- Restringir el header `Access-Control-Allow-Origin` en `internal/middleware/cors.go` antes de ir a producción.
