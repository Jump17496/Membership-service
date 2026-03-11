package global_variable

import (
	"github.com/spf13/viper"
)

var TimeZone string

// InitVariable init global variable
func InitVariable() {
	TimeZone = viper.GetString("System.TimeZone")
}
