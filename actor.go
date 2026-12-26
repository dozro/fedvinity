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
	"net/url"
	"strings"
)

type Link struct {
	Rel  string `json:"rel"`
	Type string `json:"type"`
	Href string `json:"href"`
}

type ActorFinger struct {
	Subject string   `json:"subject"`
	Aliases []string `json:"aliases"`
	Links   []Link   `json:"links"`
}

func ExtractActorId(input string) (user, domain string, ok bool, err error) {
	clean := strings.TrimPrefix(strings.TrimSpace(input), "acct:")
	clean = strings.TrimPrefix(clean, "@")

	user, domain, ok = strings.Cut(clean, "@")
	if !ok || user == "" || domain == "" {
		err = fmt.Errorf("invalid handle: %q", input)
	}
	return user, domain, ok, err
}

func ResolveActorURL(input, configuredRealHost string) (resolvedActorUrl, resolvedHtmlUrl string, err error) {
	user, _, _, err := ExtractActorId(input)
	if err != nil {
		return "", "", err
	}
	u := fmt.Sprintf("https://%s/.well-known/webfinger?resource=%s",
		configuredRealHost,
		url.QueryEscape("acct:"+user+"@"+configuredRealHost),
	)

	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Accept", "application/jrd+json, application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("webfinger returned %s", resp.Status)
	}

	var doc ActorFinger
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return "", "", err
	}

	for _, l := range doc.Links {
		if l.Rel == "self" && (l.Type == "application/activity+json" ||
			strings.HasPrefix(l.Type, "application/ld+json")) {
			resolvedActorUrl = l.Href
		}
		if l.Rel == "http://webfinger.net/rel/profile-page" && (l.Type == "text/html") {
			resolvedHtmlUrl = l.Href
		}
	}
	if resolvedActorUrl != "" || resolvedHtmlUrl != "" {
		return resolvedActorUrl, resolvedHtmlUrl, nil
	}
	return "", "", fmt.Errorf("no ActivityPub self link found for %s", user)
}
