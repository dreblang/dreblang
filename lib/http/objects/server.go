package objects

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/dreblang/dreblang/object"
	"github.com/dreblang/dreblang/vm"
	routing "github.com/qiangxue/fasthttp-routing"
	"github.com/valyala/fasthttp"
)

const ServerObj = "http:Server"

type Server struct {
	router *routing.Router
}

func NewServer() *Server {
	return &Server{
		router: routing.New(),
	}
}

func (obj *Server) Type() object.ObjectType { return ServerObj }
func (obj *Server) Inspect() string {
	return fmt.Sprintf("http:Server[%p]", obj)
}

func (obj *Server) String() string { return "Server" }

func (obj *Server) GetMember(name string) object.Object {
	switch name {
	case "listenAndServe":
		return &object.MemberFn{
			Obj: obj,
			Fn:  listenAndServe,
		}
	case "get":
		return &object.MemberFn{
			Obj: obj,
			Fn:  get,
		}
	case "post":
		return &object.MemberFn{
			Obj: obj,
			Fn:  post,
		}
	case "put":
		return &object.MemberFn{
			Obj: obj,
			Fn:  put,
		}
	case "delete":
		return &object.MemberFn{
			Obj: obj,
			Fn:  delete,
		}
	}
	return object.NewError("No member named [%s]", name)
}

func (obj *Server) SetMember(name string, value object.Object) object.Object {
	return object.NewError("No member named [%s]", name)
}

func (obj *Server) Equals(other object.Object) bool {
	return false
}

func listenAndServe(thisObj object.Object, args ...object.Object) object.Object {
	var err error
	this := thisObj.(*Server)

	server := &fasthttp.Server{
		Handler:      this.router.HandleRequest,
		LogAllErrors: true,
	}

	address := ":8000"
	switch len(args) {
	case 0:
	case 1:
		addr, ok := args[0].(*object.String)
		if !ok {
			return object.NewError("http:Server address must be a String")
		}
		address = addr.Value
	default:
		return object.NewError("http:Server listenAndServe takes at most one argument")
	}

	err = server.ListenAndServe(address)
	if err != nil {
		return object.NewError("http:Server error: %s", err)
	}
	return object.NullObject
}

func get(thisObj object.Object, args ...object.Object) object.Object {
	this := thisObj.(*Server)
	return addRoute(this.router.Get, args)
}

func post(thisObj object.Object, args ...object.Object) object.Object {
	this := thisObj.(*Server)
	return addRoute(this.router.Post, args)
}

func put(thisObj object.Object, args ...object.Object) object.Object {
	this := thisObj.(*Server)
	return addRoute(this.router.Put, args)
}

func delete(thisObj object.Object, args ...object.Object) object.Object {
	this := thisObj.(*Server)
	return addRoute(this.router.Delete, args)
}

func addRoute(register func(string, ...routing.Handler) *routing.Route, args []object.Object) object.Object {
	if len(args) == 2 {
		path, pathOk := args[0].(*object.String)
		handler, handlerOk := args[1].(*object.Closure)
		if pathOk && handlerOk && handler.Fn.NumParameters == 2 {
			register(path.Value, getHTTPHandler(handler))
			return object.NullObject
		}
	}
	return object.NewError("a route needs a path and a fn(req, res) handler")
}

// Handlers share the program's globals and closures, so they run one at a time
var handlerLock sync.Mutex

func getHTTPHandler(handler *object.Closure) func(ctx *routing.Context) error {
	return func(ctx *routing.Context) error {
		handlerLock.Lock()
		defer handlerLock.Unlock()

		currentVM := vm.GetCurrentVM()
		res := currentVM.ExecClosure(handler, NewRequest(ctx), NewResponse(ctx))

		switch resp := res.(type) {
		case *object.Error:
			ctx.Response.SetStatusCode(fasthttp.StatusInternalServerError)
			fmt.Println(resp.Message)
			return nil
		case *object.String:
			_, err := ctx.WriteString(resp.Value)
			return err
		case *object.Null:
			return nil
		}

		// Try to return a json
		data, err := json.Marshal(res)
		if err == nil {
			ctx.Response.SetBody(data)
		}
		return nil
	}
}
