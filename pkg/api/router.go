package api

import (
	"LittleLittleWeb/pkg/common"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"log"
	"reflect"
	"strings"
)

var globalGin *gin.Engine
var openApi *ApiRouter

type Handler interface {
	RegisterRoute(router *ApiRouter)
}
type ApiRouter struct {
	*gin.RouterGroup
	rpcHandlers map[string]gin.HandlerFunc
}

func NewApiRouter(routerGroup *gin.RouterGroup) *ApiRouter {
	r := &ApiRouter{
		RouterGroup: routerGroup,
		rpcHandlers: make(map[string]gin.HandlerFunc),
	}
	return r
}
func GetOpenApi() *ApiRouter {
	if openApi == nil {
		log.Default().Panicf("api is not init")
	}
	return openApi
}
func (r *ApiRouter) GET(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	log.Default().Printf("http url: %s, method: GET", r.BasePath()+relativePath)
	return r.RouterGroup.GET(relativePath, handlers...)
}

func (r *ApiRouter) POST(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	log.Default().Printf("http url: %s, method: POST", r.BasePath()+relativePath)
	return r.RouterGroup.POST(relativePath, handlers...)
}

func (r *ApiRouter) PUT(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	log.Default().Printf("http url: %s, method: PUT", r.BasePath()+relativePath)
	return r.RouterGroup.PUT(relativePath, handlers...)
}

func (r *ApiRouter) DELETE(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	log.Default().Printf("http url: %s, method: DELETE", r.BasePath()+relativePath)
	return r.RouterGroup.DELETE(relativePath, handlers...)
}

func (r *ApiRouter) RegisterHandlers(handlers ...Handler) {
	for _, h := range handlers {
		h.RegisterRoute(r)
	}
}

type ApiPrefix struct {
	OpenAPIPrefix  string
	InnerAPIPrefix string
	OpsAPIPrefix   string
}

func InitApi(prefix ApiPrefix, middlewares ...gin.HandlerFunc) {
	common.DoOnce("InitApi", func() {
		gin.SetMode(gin.ReleaseMode)
		globalGin = gin.New()

		if len(middlewares) != 0 {
			globalGin.Use(middlewares...)
		}
		openApi = NewApiRouter(globalGin.Group(prefix.OpenAPIPrefix))
		if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
			v.RegisterTagNameFunc(func(fld reflect.StructField) string {
				name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
				if name == "-" {
					return ""
				}
				return name
			})
			//validator2.InitCustomValidator(v)
		}
	})
}

func GetGlobalGin() *gin.Engine {
	return globalGin
}
