package v1

import (
	"github.com/go-chi/chi/v5"
	"github.com/mlplabs/common-go-pkg/pkg/http/response/wrapper"
	_ "github.com/mlplabs/lynway-wms/docs/swagger"
	"github.com/mlplabs/lynway-wms/internal/config"
	httpInternal "github.com/mlplabs/lynway-wms/internal/controller/http"
	"github.com/mlplabs/lynway-wms/internal/usecases/printtemplate"
	"github.com/mlplabs/lynway-wms/internal/usecases/wms"
	"github.com/mlplabs/lynway-wms/internal/webui"
	_ "github.com/mlplabs/lynway-wms/pkg/dto"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

type ServiceHandler struct {
	service   *wms.Service
	templates *printtemplate.Service
}

func NewServiceHandler(router *chi.Mux,
	cfg *config.Config,
	service *wms.Service,
	tokenVerifier httpInternal.TokenVerifier,
	templates *printtemplate.Service,
) {
	h := &ServiceHandler{
		service:   service,
		templates: templates,
	}

	wrap := wrapper.NewWrapper()
	router.NotFound(webui.Handler().ServeHTTP)

	router.Route("/v1", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Get("/docs/*", httpSwagger.Handler(
				httpSwagger.URL("doc.json"),
			))
		})
		r.Group(func(r chi.Router) {
			r.Route("/system", func(r chi.Router) {
				r.Get("/info", wrap.Data(h.getSystemInfo)) // системная информация
				r.Get("/connect-qr", h.getSystemConnectQR) // QR подключения картинкой
			})
			r.Route("/auth", func(r chi.Router) {
				r.Post("/login", wrap.Data(h.login)) // Логин
			})
		})

		r.Group(func(r chi.Router) {
			r.Use(httpInternal.Auth(cfg, tokenVerifier))
			r.Post("/auth/change-password", wrap.Empty(h.changePassword))
			r.Get("/me", wrap.Data(h.getMe)) // Профиль и настройки текущего пользователя
			r.Get("/me/settings", wrap.Data(h.getMySettings))
			r.Patch("/me/settings", wrap.Data(h.updateMySettings))
			r.Route("/settings", func(r chi.Router) {
				r.Get("/base/print", wrap.Data(h.getBasePrintSettings))
				r.Patch("/base/print", wrap.Data(h.updateBasePrintSettings))
				r.Get("/users/{id}/print", wrap.Data(h.getUserPrintSettings))
				r.Patch("/users/{id}/print", wrap.Data(h.updateUserPrintSettings))
			})
			r.Get("/scan", wrap.Data(h.scan))
			r.Route("/warehouses", func(r chi.Router) {
				r.Get("/", wrap.Data(h.listWarehouses))
				r.Patch("/{id}", wrap.Data(h.updateWarehouse))
			})
			r.Route("/zones", func(r chi.Router) {
				r.Get("/", wrap.Data(h.listZones))
			})
			r.Route("/cells", func(r chi.Router) {
				r.Get("/", wrap.Data(h.listCells))
				r.Get("/{id}", wrap.Data(h.getCellById))
				r.Patch("/{id}", wrap.Data(h.updateCell))

				r.Post("/generate", wrap.Data(h.generateCells))                   // генерация ячеек
				r.Post("/batch-print", wrap.Data(h.batchPrintCellsByAxes))        // массовая печать ячеек
				r.Post("/batch-delete-axes", wrap.Data(h.batchDeleteCellsByAxes)) // массовое удаление ячеек по координатам
				r.Post("/batch-delete", wrap.Data(h.batchDeleteCells))            // массовое удаление ячеек по списку ID
			})
			r.Get("/topology/tree", wrap.Data(h.getTopologyTree))
			r.Get("/topology/cells", wrap.Data(h.listTopologyCells))

			r.Route("/containers", func(r chi.Router) {
				r.Post("/", wrap.Data(h.createContainer))
				r.Get("/{id}", wrap.Data(h.getContainerById))
			})
			r.Get("/balances", wrap.Data(h.listBalances))
			r.Get("/history", wrap.Data(h.listHistory))
			r.Route("/items", func(r chi.Router) {
				r.Get("/", wrap.Data(h.listItems))         // список товаров
				r.Get("/search", wrap.Data(h.searchItems)) // глобальный поиск по товарам
				r.Get("/barcodes/search", wrap.Data(h.searchItemsByBarcode))
				r.Get("/suggest", wrap.Data(h.itemsSuggest))  // подсказки
				r.Post("/resolve", wrap.Data(h.itemsResolve)) // редактирование
				r.Get("/{id}", wrap.Data(h.getItemById))      // элемент
				r.Patch("/{id}", wrap.Data(h.updateItem))     // обновление
				r.Delete("/{id}", wrap.Empty(h.deleteItem))
				r.Get("/{id}/details", wrap.Data(h.getItemDetails))
				r.Post("/{id}/images", wrap.Data(h.uploadItemImage))
				r.Get("/{id}/images/{imageId}/file", wrap.Empty(h.getItemImageFile))
				r.Delete("/{id}/images/{imageId}", wrap.Empty(h.deleteItemImage))
				r.Route("/tags", func(r chi.Router) {
					r.Get("/suggest", wrap.Data(h.tagsSuggest))
					r.Get("/search", wrap.Data(h.searchItemsByTag))
				})
			})
			r.Route("/manufacturers", func(r chi.Router) {
				r.Get("/", wrap.Data(h.listManufacturers))
				r.Get("/suggest", wrap.Data(h.manufacturersSuggest))
				r.Get("/search", wrap.Data(h.searchManufacturers))
				r.Post("/resolve", wrap.Data(h.manufacturersResolve))
				r.Get("/{id}", wrap.Data(h.getManufacturerById))
				r.Patch("/{id}", wrap.Data(h.updateManufacturer))
				r.Delete("/{id}", wrap.Empty(h.deleteManufacturer))
			})
			r.Route("/users", func(r chi.Router) {
				r.Get("/", wrap.Data(h.getUsers))
				r.Post("/", wrap.Data(h.createUser))
				r.Patch("/{id}", wrap.Data(h.updateUser))
			})
			r.Route("/agents", func(r chi.Router) {
				r.Get("/", wrap.Data(h.listAgents))
				r.Post("/", wrap.Data(h.createAgent))
				r.Patch("/{id}", wrap.Data(h.updateAgent))
				r.Post("/{id}/token", wrap.Data(h.rotateAgentToken))
			})
			r.Route("/print-jobs", func(r chi.Router) {
				r.Get("/", wrap.Data(h.listPrintJobs))
			})
			r.Route("/print-templates", func(r chi.Router) {
				r.Get("/", wrap.Data(h.listPrintTemplates))
				r.Post("/", wrap.Data(h.createPrintTemplate))
				r.Post("/preview", wrap.Data(h.previewPrintTemplate))
				r.Get("/{id}", wrap.Data(h.getPrintTemplate))
				r.Patch("/{id}", wrap.Data(h.updatePrintTemplate))
				r.Delete("/{id}", wrap.Empty(h.deletePrintTemplate))
			})
			r.Route("/storage", func(r chi.Router) {
				r.Get("/search", wrap.Data(h.storageSearch))
				r.Group(func(r chi.Router) {
					r.Use(httpInternal.RequireIdempotencyKey())
					r.Route("/items", func(r chi.Router) {
						r.Post("/receive", wrap.Data(h.receiveItem))
						r.Post("/move", wrap.Data(h.moveItem))
						r.Post("/dispatch", wrap.Data(h.dispatchItem))
					})

					r.Route("/containers", func(r chi.Router) {
						r.Post("/place", wrap.Data(h.placeContainer))
						r.Post("/move", wrap.Data(h.moveContainer))
						r.Post("/dispatch", wrap.Data(h.dispatchContainer))
						r.Post("/nest", wrap.Data(h.nestContainer))
						r.Post("/unnest", wrap.Data(h.unnestContainer))
					})
				})
			})
		})
		// с токеном агента (без JWT)
		r.Group(func(r chi.Router) {
			r.Use(httpInternal.AgentTokenValidate(service))
			r.Route("/print", func(r chi.Router) {
				r.Route("/agents", func(r chi.Router) {
					r.Post("/sync", wrap.Empty(h.createAgentInfo))
				})
				r.Get("/tasks", wrap.Data(h.getPrintTask))
				r.Post("/tasks/status", wrap.Empty(h.updatePrintTaskStatus))
			})
		})
	})
}
