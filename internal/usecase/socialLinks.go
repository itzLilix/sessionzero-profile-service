package usecase

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/itzLilix/sessionzero-shared/dtos"
	"github.com/itzLilix/sessionzero-shared/validation"
)

var platformHosts = map[string][]string{
	"telegram":      {"t.me", "telegram.me"},
	"discord":       {"discord.gg", "discord.com"},
	"twitch":        {"twitch.tv"},
	"youtube":       {"youtube.com", "youtu.be"},
	"x":             {"twitter.com", "x.com"},
	"patreon":       {"patreon.com"},
	"vkontakte":     {"vk.com"},
	"odnoklassniki": {"ok.ru"},
	"facebook":      {"facebook.com"},
	"instagram":     {"instagram.com"},
	"tiktok":        {"tiktok.com"},
	"bluesky":       {"bsky.app"},
	"whatsapp":      {"wa.me", "whatsapp.com"},
	"pinterest":     {"pinterest.com", "pinterest.ru"},
	"kofi":          {"ko-fi.com"},
	"roll20":        {"roll20.net"},
	"reddit":        {"reddit.com"},
	"snapchat":      {"snapchat.com"},
}

// normalizeLinks keeps nil as nil: a request without links leaves them alone,
// an empty list removes them all.
func normalizeLinks(links []dtos.Link) ([]dtos.Link, error) {
	if links == nil {
		return nil, nil
	}
	out := make([]dtos.Link, 0, len(links))
	var fields validation.Fields
	for i, link := range links {
		normalized, err := validateAndNormalize(link)
		if err != nil {
			for _, field := range validation.From(err) {
				field.Field = fmt.Sprintf("links.%d.url", i)
				fields = append(fields, field)
			}
			continue
		}
		out = append(out, normalized)
	}
	return out, invalid(fields)
}

func validateAndNormalize(link dtos.Link) (dtos.Link, error) {
	u, err := url.Parse(link.URL)
	if err != nil || u.Host == "" {
		return dtos.Link{}, invalidField("url", validation.InvalidFormat)
	}

	host := strings.ToLower(u.Host)
	host = strings.TrimPrefix(host, "www.")
	host = strings.TrimPrefix(host, "m.")
	host = strings.TrimPrefix(host, "old.")
	host = strings.TrimPrefix(host, "new.")

	if !slices.Contains(platformHosts[link.Type], host) {
		return dtos.Link{}, invalidField("url", validation.Unsupported)
	}

	u.Scheme = "https"
	u.RawQuery = ""
	u.Fragment = ""

	return dtos.Link{
		Type: link.Type,
		URL:  u.String(),
	}, nil
}
