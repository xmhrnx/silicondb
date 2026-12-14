package source

import (
	"strings"
)

// parseSoC extracts specs from a NanoReview phone/tablet SoC page. Those
// pages have their own wording ("CPU Architecture", "Frequency", "Process",
// "Total shaders") and report Geekbench 6 as a "single / multi" pair.
func parseSoC(page []byte) map[string]any {
	body := text(page)
	out := map[string]any{}
	put := func(key string, v any) {
		if _, ok := out[key]; !ok {
			out[key] = v
		}
	}

	if v := nanoValue(body, "Instruction set"); v != "" && v != "-" {
		put("isa", v)
	}
	if v := nanoValue(body, "Model number"); v != "" && v != "-" {
		put("model_number", v)
	}
	if v := nanoValue(body, "Announced"); v != "" && v != "-" {
		put("announced", v)
	}
	if v := nanoValue(body, "Class"); v != "" && v != "-" {
		put("market_class", v)
	}
	if v := nanoValue(body, "Cores"); v != "" {
		if c, ok := toNumber(v); ok {
			put("cores", c)
		}
	}
	if v := nanoValue(body, "Frequency"); v != "" {
		if c, ok := clockMHz(v); ok {
			put("boost_clock_mhz", c)
		}
	}
	// "1x 3.25 GHz – Cortex-X4" lines give the core layout and the split
	// between performance and efficiency cores. On these pages the three
	// clusters run together without separators, so the raw text is searched.
	if cfg, cores, p, e := socCoreConfig(body); cfg != "" {
		put("core_config", cfg)
		if cores > 0 {
			put("cores", float64(cores))
		}
		if p > 0 {
			put("performance_cores", float64(p))
		}
		if e > 0 {
			put("efficiency_cores", float64(e))
		}
	}
	if v := nanoValue(body, "L1 cache"); v != "" {
		if kb, ok := cacheSizeKB(v); ok {
			put("l1_cache_kb", kb)
		}
	}
	if v := nanoValue(body, "L2 cache"); v != "" {
		if kb, ok := cacheSizeKB(v); ok {
			put("l2_cache_kb", kb)
		}
	}
	if v := nanoValue(body, "L3 cache"); v != "" {
		if kb, ok := cacheSizeKB(v); ok {
			put("l3_cache_kb", kb)
		}
	}
	if v := nanoValue(body, "Process"); v != "" {
		if nm, ok := processNM(v); ok {
			put("process_nm", nm)
		}
	}
	if v := nanoValue(body, "Transistor count"); v != "" {
		if c, ok := transistors(v); ok {
			put("transistors", c)
		}
	}
	if v := nanoValue(body, "TDP (Sustained Power Limit)"); v != "" {
		if c, _, ok := parseNumber(v); ok {
			put("tdp_w", c)
		}
	}
	if v := nanoValue(body, "Manufacturing"); v != "" && v != "-" {
		put("foundry", v)
	}

	// Graphics.
	if v := nanoValue(body, "GPU name"); v != "" && v != "-" {
		put("gpu", v)
	}
	// The GPU row is labelled just "Architecture", but the CPU core layout
	// also mentions the word, so only take the value inside the graphics
	// block, which starts at "GPU name".
	if v := nanoValue(graphicsSection(body), "Architecture"); v != "" && v != "-" {
		put("gpu_architecture", v)
	}
	if v := nanoValue(body, "GPU frequency"); v != "" {
		if c, ok := clockMHz(v); ok {
			put("gpu_clock_mhz", c)
		}
	}
	if v := nanoValue(body, "Pipelines"); v != "" {
		if c, ok := toNumber(v); ok {
			put("compute_units", c)
			put("gpu_cores", c)
		}
	}
	if v := nanoValue(body, "Shading units"); v != "" {
		if c, ok := toNumber(v); ok {
			put("shading_units", c)
		}
	}
	if v := nanoValue(body, "Total shaders"); v != "" {
		if c, ok := toNumber(v); ok {
			put("execution_units", c)
		}
	}
	if v := nanoValue(body, "FLOPS"); v != "" {
		if f, ok := flops(v); ok {
			put("fp32_tflops", f)
		}
	}
	var apis []string
	for _, a := range []struct{ label, name string }{
		{"Vulkan version", "Vulkan"}, {"OpenCL version", "OpenCL"}, {"DirectX version", "DirectX"},
	} {
		if v := nanoValue(body, a.label); v != "" && v != "-" {
			apis = append(apis, a.name+" "+v)
		}
	}
	if len(apis) > 0 {
		put("graphics_api", apis)
	}

	// Memory.
	if v := nanoValue(body, "Memory type"); v != "" && v != "-" {
		put("memory_type", v)
	}
	if v := nanoValue(body, "Memory frequency"); v != "" {
		if c, ok := clockMHz(v); ok {
			put("memory_speed_mts", c)
		}
	}
	// NanoReview labels this "Gb/s" but means GB/s, the same figure the
	// rest of the database uses.
	if v := nanoValue(body, "Max bandwidth"); v != "" {
		if c, _, ok := parseNumber(v); ok {
			put("memory_bandwidth_gbs", c)
		}
	}
	if v := nanoValue(body, "Max size"); v != "" {
		if mb, ok := capacityMB(v); ok {
			put("max_memory_mb", mb)
		}
	}
	if v := nanoValue(body, "Bus"); v != "" {
		// "4x 16 Bit" means four 16-bit channels.
		if ch, _, ok := parseNumber(v); ok && ch > 0 {
			put("memory_channels", ch)
			if bits, _, ok := parseNumber(strings.TrimSpace(afterX(v))); ok {
				put("memory_bus_bits", ch*bits)
			}
		}
	}

	// Wireless and storage.
	if v := nanoValue(body, "Modem"); v != "" && v != "-" {
		put("modem", v)
	}
	var conn []string
	for _, label := range []string{"Wi-Fi", "Bluetooth"} {
		if v := nanoValue(body, label); v != "" && v != "-" {
			conn = append(conn, label+" "+v)
		}
	}
	if v := nanoValue(body, "5G support"); strings.EqualFold(v, "yes") {
		conn = append(conn, "5G")
	}
	if v := nanoValue(body, "Storage type"); v != "" && v != "-" {
		conn = append(conn, v+" storage")
	}
	if len(conn) > 0 {
		put("connectivity", conn)
	}

	// Benchmarks: "Geekbench 6 CPU 2186 / 7422".
	if single, multi, ok := socGeekbench(body); ok {
		put("geekbench6_single", single)
		put("geekbench6_multi", multi)
	}
	return out
}
