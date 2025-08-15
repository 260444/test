package global

import (
	"github.com/260444/myutils/conf"
	"gorm.io/gorm"
)

var Config *conf.Config
var DB *gorm.DB
