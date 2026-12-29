package config

func (c Config) Merge(cfg Config) Config {
	if len(cfg.Sites) == 0 {
		return c
	}

	if len(c.Sites) == 0 {
		return cfg
	}

	sites := make([]Site, 0, len(c.Sites)+len(cfg.Sites))
	matchedCfg := make([]bool, len(cfg.Sites))

	unmatched := make([]Site, 0, len(c.Sites))
	for _, site := range c.Sites {
		found := false

		for i, cfgSite := range cfg.Sites {
			if !cfgSite.Match(site) {
				continue
			}

			// Only the first match overrides the site, but later matches
			// (such as an addressless fallback) aren't new sites either.
			matchedCfg[i] = true
			if !found {
				sites = append(sites, site.Merge(cfgSite))
				found = true
			}
		}

		if !found {
			unmatched = append(unmatched, site)
		}
	}

	sites = append(sites, unmatched...)
	for i, site := range cfg.Sites {
		if !matchedCfg[i] {
			sites = append(sites, site)
		}
	}

	return Config{Sites: sites}
}

func (s Site) Match(site Site) bool {
	if s.Address == "" {
		return s.Type == site.Type
	}

	return s.Type == site.Type && s.Address == site.Address
}

func (s Site) Merge(override Site) Site {
	if s.Type == "" {
		s.Type = override.Type
	}

	if s.Address == "" {
		s.Address = override.Address
	}

	if s.Auth == nil && override.Auth != nil {
		s.Auth = override.copy()
	}

	return s
}
