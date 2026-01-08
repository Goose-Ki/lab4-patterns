package chain

import "fmt"

type Handler interface {
	SetNext(handler Handler) Handler
	Handle(request string) string
}

type BaseHandler struct {
	next Handler
}

func (h *BaseHandler) SetNext(handler Handler) Handler {
	h.next = handler
	return handler
}

func (h *BaseHandler) Handle(request string) string {
	if h.next != nil {
		return h.next.Handle(request)
	}
	return ""
}

type AuthenticationHandler struct {
	BaseHandler
}

func (h *AuthenticationHandler) Handle(request string) string {
	if request == "auth" {
		return "Аутентификация пройдена"
	}
	fmt.Println("AuthenticationHandler: передаю дальше")
	return h.BaseHandler.Handle(request)
}

type AuthorizationHandler struct {
	BaseHandler
}

func (h *AuthorizationHandler) Handle(request string) string {
	if request == "admin" {
		return "Доступ разрешен для администратора"
	}
	fmt.Println("AuthorizationHandler: передаю дальше")
	return h.BaseHandler.Handle(request)
}

type LoggingHandler struct {
	BaseHandler
}

func (h *LoggingHandler) Handle(request string) string {
	if request == "log" {
		return "Логирование выполнено"
	}
	fmt.Println("LoggingHandler: передаю дальше")
	return h.BaseHandler.Handle(request)
}
