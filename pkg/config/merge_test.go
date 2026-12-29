package config_test

import (
	"testing"

	"github.com/cardil/ghet/pkg/config"
	"github.com/stretchr/testify/assert"
)

func TestMerge(t *testing.T) {
	const (
		token     = "token"
		ghaddress = "github.com"
	)
	cfg := config.Config{
		Sites: []config.Site{{
			Type: config.TypeGitHub,
			Auth: &config.Auth{
				Token: token,
			},
		}},
	}
	defaults := config.Config{
		Sites: []config.Site{{
			Type:    config.TypeGitHub,
			Address: ghaddress,
		}},
	}
	merged := defaults.Merge(cfg)

	assert.Len(t, merged.Sites, 1)
	assert.Equal(t, config.Site{
		Type:    config.TypeGitHub,
		Address: ghaddress,
		Auth: &config.Auth{
			Token: token,
		},
	}, merged.Sites[0])
}

func TestMergeDisjointSites(t *testing.T) {
	public := config.Site{Type: config.TypeGitHub, Address: "github.com"}
	enterprise := config.Site{Type: config.TypeGitHub, Address: "github.example.org"}
	defaults := config.Config{Sites: []config.Site{public}}
	cfg := config.Config{Sites: []config.Site{enterprise}}

	assert.Equal(t, []config.Site{public, enterprise}, defaults.Merge(cfg).Sites)
}

func TestMergePreservesUnmatchedSites(t *testing.T) {
	public := config.Site{Type: config.TypeGitHub, Address: "github.com"}
	enterprise := config.Site{Type: config.TypeGitHub, Address: "github.example.org"}
	other := config.Site{Type: "gitlab", Address: "gitlab.example.org"}
	private := config.Site{
		Type:    config.TypeGitHub,
		Address: "private.example.org",
		Auth:    &config.Auth{Token: "private-token"},
	}
	override := config.Site{Type: config.TypeGitHub, Auth: &config.Auth{Token: "public-token"}}

	defaults := config.Config{Sites: []config.Site{other, public}}
	cfg := config.Config{Sites: []config.Site{enterprise, override, private}}
	merged := defaults.Merge(cfg)

	// Keep the existing matched-first order, then append new sites in config order.
	assert.Equal(t, []config.Site{
		{Type: config.TypeGitHub, Address: public.Address, Auth: override.Auth},
		other, enterprise, private,
	}, merged.Sites)
}

func TestMergeSitesWithoutAuth(t *testing.T) {
	public := config.Site{Type: config.TypeGitHub, Address: "github.com"}
	enterprise := config.Site{Type: config.TypeGitHub, Address: "github.example.org"}
	defaults := config.Config{Sites: []config.Site{public}}
	cfg := config.Config{Sites: []config.Site{public, enterprise}}

	assert.Equal(t, cfg.Sites, defaults.Merge(cfg).Sites)
}

func TestMergeKeepsFirstMatchWithoutAppendingOtherMatches(t *testing.T) {
	public := config.Site{Type: config.TypeGitHub, Address: "github.com"}
	explicit := config.Site{Type: public.Type, Address: public.Address, Auth: &config.Auth{Token: "first"}}
	fallback := config.Site{Type: public.Type, Auth: &config.Auth{Token: "second"}}
	defaults := config.Config{Sites: []config.Site{public}}
	cfg := config.Config{Sites: []config.Site{explicit, fallback}}

	assert.Equal(t, []config.Site{explicit}, defaults.Merge(cfg).Sites)
}
