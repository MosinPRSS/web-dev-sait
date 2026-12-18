package swagger

import (
	_ "embed"

	"web_dev/docs"

	"github.com/gofiber/fiber/v3"
	"github.com/swaggo/swag"
)

// Статика Swagger UI захардкоджена в бинарник через go:embed:
// страница не зависит от внешнего CDN и работает оффлайн.

//go:embed static/swagger-ui/swagger-ui.css
var swaggerUICSS []byte

//go:embed static/swagger-ui/swagger-ui-bundle.js
var swaggerUIBundleJS []byte

// indexHTML - страница Swagger UI, ассеты берём с этого же сервера
const indexHTML = `<!doctype html>
<html lang="ru">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Material Express API — Swagger UI</title>
  <link rel="stylesheet" href="/swagger/ui.css">
</head>
<body>
<div id="swagger-ui"></div>
<script src="/swagger/ui.js"></script>
<script>
  window.addEventListener('load', () => {
    SwaggerUIBundle({
      url: '/swagger/doc.json',
      dom_id: '#swagger-ui',
      // авторизация Bearer сохраняется между перезагрузками страницы
      persistAuthorization: true,
    });
  });
</script>
</body>
</html>`

// init - спека генерируется относительной (без host): Swagger UI берёт текущий origin
func init() {
	docs.SwaggerInfo.Host = ""
	docs.SwaggerInfo.BasePath = "/"
}

// Routes - регистрация роутов OpenAPI-документации:
//
//	GET /swagger          - Swagger UI (HTML)
//	GET /swagger/doc.json - OpenAPI 2.0 спецификация (JSON)
//	GET /swagger/ui.css   - стили Swagger UI (embedded)
//	GET /swagger/ui.js    - бандл Swagger UI (embedded)
func Routes(a *fiber.App) {
	a.Get("/swagger", func(c fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
		return c.SendString(indexHTML)
	})

	a.Get("/swagger/doc.json", func(c fiber.Ctx) error {
		spec, err := swag.ReadDoc(docs.SwaggerInfo.InstanceName())
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "failed to read OpenAPI spec")
		}
		c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)
		return c.SendString(spec)
	})

	a.Get("/swagger/ui.css", func(c fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, "text/css; charset=utf-8")
		return c.Send(swaggerUICSS)
	})

	a.Get("/swagger/ui.js", func(c fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, "application/javascript; charset=utf-8")
		return c.Send(swaggerUIBundleJS)
	})
}
