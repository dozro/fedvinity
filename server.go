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
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func StartServer(config Configuration) {
	if !config.DevMode {
		logrus.Info("Running in release mode")
		gin.SetMode(gin.ReleaseMode)
	} else {
		logrus.Warn("Running in debug mode; Don't do this in production environments!!!")
	}

	r := gin.Default()

	r.GET("/.well-known/webfinger", func(c *gin.Context) {
		reqRsrc := c.Query("resource")
		// user, domain, _, _ := ExtractActorId(reqRsrc)
		resolvedActorUrl, resolvedHtmlUrl, err := ResolveActorURL(reqRsrc, config.UnvanityHost)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "fuck"})
			return
		}

		payload := ActorFinger{
			Subject: reqRsrc,
			Aliases: []string{reqRsrc},
			Links: []Link{
				Link{
					Rel:  "self",
					Type: "application/activity+json",
					Href: resolvedActorUrl,
				},
				Link{
					Rel:  "http://webfinger.net/rel/profile-page",
					Type: "text/html",
					Href: resolvedHtmlUrl,
				},
			},
		}

		raw, err := json.Marshal(payload)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "marshal failed"})
			return
		}

		c.Data(http.StatusOK, "application/jrd+json; charset=utf-8", raw)
	})

	logrus.Infof("Starting Server, listening on 0.0.0.0:%d", config.Port)

	r.Run(fmt.Sprintf("0.0.0.0:%d", config.Port))
}
