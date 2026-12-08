package ping

import "go.laravel.com/web"

func Show(*web.Request) *web.Response {
	return web.JSON(map[string]string{"message": "pong"})
}
