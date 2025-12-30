package context

import (
	"github.com/waset/hik_cloud/config"
	"github.com/waset/hik_cloud/credential"
)

type Context struct {
	*config.Config
	credential.AccessTokenHandle
}
