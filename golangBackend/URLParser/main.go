package main

import (
	"net/url"
	"strings"
)

func newParsedURL(urlString string) ParsedURL {
	parsedUrl, err := url.Parse(urlString)
	if err != nil {
		return ParsedURL{}
	}

	pass, _ := parsedUrl.User.Password()
	hostParts := strings.Split(parsedUrl.Host, ":")

	var portNum string
	if len(hostParts) < 2 {
		portNum = ""
	} else {
		portNum = hostParts[1]
	}

	return ParsedURL{
		protocol: parsedUrl.Scheme,
		username: parsedUrl.User.Username(),
		password: pass,
		hostname: hostParts[0],
		port:     portNum,
		pathname: parsedUrl.Path,
		search:   parsedUrl.RawQuery,
		hash:   	parsedUrl.Fragment,
	}
}
