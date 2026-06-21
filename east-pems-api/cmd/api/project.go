package api

import "east-pems/app/project/router"

func init() {
	AppRouters = append(AppRouters, router.InitRouter)
}
