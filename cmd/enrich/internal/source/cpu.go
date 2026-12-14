package source

import "strings"

// parseCPU extracts spec values from a NanoReview CPU page.
func parseCPU(page []byte) map[string]any {
	body := text(page)
	out := map[string]any{}
	put := func(key string, v any) {
		if _, ok := out[key]; !ok {
			out[key] = v
		}
	}

	if v := nanoValue(body, "Model number"); v != "" && v != "-" {
		put("model_number", v)
	}
	if v := nanoValue(body, "Instruction Set"); v != "" && v != "-" {
		put("isa", v)
	}
	if v := nanoValue(body, "Codename"); v != "" && v != "-" {
		put("codename", stripParens(v))
	}
	if v := nanoValue(body, "Peak Temperature"); v != "" {
		if c, _, ok := parseNumber(v); ok {
			put("peak_temperature_c", c)
		}
	}
	if v := nanoValue(body, "Unlocked Multiplier"); v != "" {
		switch strings.ToLower(v) {
		case "yes":
			put("unlocked_multiplier", true)
		case "no":
			put("unlocked_multiplier", false)
		}
	}
	if v := nanoValue(body, "Fabrication Process"); v != "" {
		if nm, ok := processNM(v); ok {
			put("process_nm", nm)
		}
	}
	if v := nanoValue(body, "Transistors"); v != "" {
		if c, ok := transistors(v); ok {
			put("transistors", c)
		}
	}
	if v := nanoValue(body, "Die Size"); v != "" {
		if c, _, ok := parseNumber(v); ok {
			put("die_size_mm2", c)
		}
	}
	if v := nanoValue(body, "TDP (PL1)"); v != "" {
		if c, _, ok := parseNumber(v); ok {
			put("tdp_w", c)
		}
	}
	if v := nanoValue(body, "Socket"); v != "" && v != "-" {
		put("socket", v)
	}

	// Clocks: the P-core figures apply to the whole chip for x86 parts.
	base := firstNonEmpty(nanoValue(body, "Base Frequency (P)"), nanoValue(body, "Base Frequency (E)"))
	if c, ok := clockMHz(base); ok {
		put("base_clock_mhz", c)
	}
	boost := firstNonEmpty(nanoValue(body, "Turbo Boost Frequency (P)"), nanoValue(body, "Turbo Frequency (P)"))
	if c, ok := clockMHz(boost); ok {
		put("boost_clock_mhz", c)
	}

	if v := nanoValue(body, "Total Cores"); v != "" {
		if c, ok := toNumber(v); ok {
			put("cores", c)
		}
	}
	if v := nanoValue(body, "Total Threads"); v != "" {
		if c, ok := toNumber(v); ok {
			put("threads", c)
		}
	}
	if v := nanoValue(body, "P-Cores"); v != "" {
		if c, ok := toNumber(v); ok {
			put("performance_cores", c)
		}
	}
	if v := nanoValue(body, "E-Cores"); v != "" {
		if c, ok := toNumber(v); ok {
			put("efficiency_cores", c)
		}
	}

	// Caches are given per core for L1/L2 and shared for L3.
	cores, _ := out["cores"].(float64)
	if kb, ok := nanoValueKB(body, "L1 Cache", "per core", cores); ok {
		put("l1_cache_kb", kb)
	}
	if kb, ok := nanoValueKB(body, "L2 Cache", "per core", cores); ok {
		put("l2_cache_kb", kb)
	}
	if kb, ok := nanoValueKB(body, "L3 Cache", "", 1); ok {
		put("l3_cache_kb", kb)
	}

	// Integrated graphics. The specification table labels the row "Integrated
	// GPU"; the "Integrated Graphics" heading higher up is a score, so it must
	// not be used.
	// "No" means the chip has no integrated graphics, which the spec should
	// simply omit rather than show as the word "No".
	if v := nanoValue(body, "Integrated GPU"); v != "" && v != "-" && !strings.EqualFold(v, "no") {
		put("gpu", v)
	}
	if v := nanoValue(body, "GPU Boost Clock"); v != "" {
		if c, ok := clockMHz(v); ok {
			put("gpu_boost_clock_mhz", c)
		}
	}
	if v := nanoValue(body, "GPU Base Clock"); v != "" {
		if c, ok := clockMHz(v); ok {
			put("gpu_clock_mhz", c)
		}
	}
	if v := nanoValue(body, "Shading Units"); v != "" {
		if c, ok := toNumber(v); ok {
			put("shading_units", c)
		}
	}
	if v := nanoValue(body, "Execution Units"); v != "" {
		if c, ok := toNumber(v); ok {
			put("execution_units", c)
		}
	}
	if v := nanoValue(body, "TMUs"); v != "" {
		if c, ok := toNumber(v); ok {
			put("tmus", c)
		}
	}
	if v := nanoValue(body, "ROPs"); v != "" {
		if c, ok := toNumber(v); ok {
			put("rops", c)
		}
	}
	if v := nanoValue(body, "iGPU FLOPS"); v != "" {
		if f, ok := flops(v); ok {
			put("fp32_tflops", f)
		}
	}

	// Memory support.
	if v := nanoValue(body, "Max. Memory Size"); v != "" {
		if mb, ok := capacityMB(v); ok {
			put("max_memory_mb", mb)
		}
	}
	if v := nanoValue(body, "Memory Channels"); v != "" {
		if c, ok := toNumber(v); ok {
			put("memory_channels", c)
		}
	}
	if v := nanoValue(body, "Max. Memory Bandwidth"); v != "" {
		if c, _, ok := parseNumber(v); ok {
			put("memory_bandwidth_gbs", c)
		}
	}
	if v := nanoValue(body, "ECC Support"); v != "" {
		switch strings.ToLower(v) {
		case "yes":
			put("ecc_memory", true)
		case "no":
			put("ecc_memory", false)
		}
	}
	if v := memoryTypes(body); len(v) > 0 {
		put("memory_type", strings.Join(v, " / "))
		if mts, ok := topMemorySpeed(v); ok {
			put("memory_speed_mts", mts)
		}
	}

	// PCI Express.
	if v := nanoValue(body, "PCI Express Version"); v != "" && v != "-" {
		put("pcie_version", v)
	}
	if v := nanoValue(body, "PCI Express Lanes"); v != "" {
		if c, ok := toNumber(v); ok {
			put("pcie_lanes", c)
		}
	}

	// Benchmarks. NanoReview reports Cinebench 2024 and Geekbench 6, which
	// are the scores this database shows.
	for key, label := range map[string]string{
		"geekbench6_single":     "Geekbench 6 (Single-Core)",
		"geekbench6_multi":      "Geekbench 6 (Multi-Core)",
		"cinebench_2024_single": "Cinebench 2024 (Single)",
		"cinebench_2024_multi":  "Cinebench 2024 (Multi)",
	} {
		if v := nanoValue(body, label); v != "" {
			if f, _, ok := parseNumber(v); ok {
				put(key, f)
			}
		}
	}

	// Technologies become the instruction-set extensions list.
	if v := technologies(body); len(v) > 0 {
		put("instruction_sets", v)
	}
	return out
}
