//    Fedvinity - Giving your federated social media a vanity front
//    Copyright (C) 2026  Rye <github.com/dozro>
//
//    This program is free software: you can redistribute it and/or modify
//    it under the terms of the GNU Affero General Public License as published by
//    the Free Software Foundation, either version 3 of the License, or
//    (at your option) any later version.
//
//    This program is distributed in the hope that it will be useful,
//    but WITHOUT ANY WARRANTY; without even the implied warranty of
//    MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
//    GNU Affero General Public License for more details.
//
//    You should have received a copy of the GNU Affero General Public License
//    along with this program.  If not, see <https://www.gnu.org/licenses/>.

package main

import (
	"codeberg.org/dozrye/golang_simpleconfig"
)

var configHandler golang_simpleconfig.SimpleConfigHandler

type Configuration struct {
	Port         int
	Host         string
	VanityHost   string
	UnvanityHost string
	DevMode      bool
}

func ReadConfig() Configuration {
	configHandler.InitV2(golang_simpleconfig.SimpleConfigHandlerCreationArgs{
		UseEnvValues:  true,
		EnvPrefix:     "FEDVINITY",
		FlagLowerCase: false,
		ReadCmdFlags:  false,
		DontPropagate: false,
		IgnoreErrors:  false,
	})
	hostName := configHandler.GetStringOption(golang_simpleconfig.ConfigEntry{Key: "host_name", Description: "Hostname of THIS server", DefaultString: "example.social"})
	vanityHostname := configHandler.GetStringOption(golang_simpleconfig.ConfigEntry{Key: "vanity_host", Description: "Hostname of THIS server", DefaultString: "example.social"})
	listenPort := configHandler.GetIntOption(golang_simpleconfig.ConfigEntry{Key: "port", Description: "Port to listen on", DefaultInt: 32666})
	unvanity := configHandler.GetStringOption(golang_simpleconfig.ConfigEntry{Key: "real_host", Description: "Hostname of REAL server", DefaultString: "social.example.org"})
	devMode := configHandler.GetBooleanOption(golang_simpleconfig.ConfigEntry{Key: "dev_mode", DefaultBool: false, Description: "development mode.only set to true in dev setups"})
	configHandler.ParseFlags()
	return Configuration{
		Host:         *hostName,
		Port:         *listenPort,
		VanityHost:   *vanityHostname,
		UnvanityHost: *unvanity,
		DevMode:      *devMode,
	}
}
