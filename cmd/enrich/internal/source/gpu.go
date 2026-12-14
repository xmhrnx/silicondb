package source

import "strings"

// parseGPU extracts spec values from a NanoReview graphics card page.
func parseGPU(page []byte) map[string]any {
	body := text(page)
	out := map[string]any{}
	put := func(key string, v any) {
		if _, ok := out[key]; !ok {
			out[key] = v
		}
	}

	if v := nanoValue(body, "Architecture"); v != "" && v != "-" {
		put("microarchitecture", v)
	}
	if v := nanoValue(body, "GPU Codename"); v != "" && v != "-" {
		put("codename", v)
	}
	if v := nanoValue(body, "Launch price (MSRP)"); v != "" && v != "-" {
		if c, _, ok := parseNumber(v); ok {
			put("launch_price_usd", c)
		}
	}
	if v := nanoValue(body, "Base Clock"); v != "" {
		if c, ok := clockMHz(v); ok {
			put("gpu_clock_mhz", c)
		}
	}
	if v := nanoValue(body, "Boost Clock"); v != "" {
		if c, ok := clockMHz(v); ok {
			put("gpu_boost_clock_mhz", c)
		}
	}
	if v := nanoValue(body, "Shading Units"); v != "" {
		if c, ok := toNumber(v); ok {
			put("shading_units", c)
		}
	}
	if v := nanoValue(body, "Texture Mapping Units (TMUs)"); v != "" {
		if c, ok := toNumber(v); ok {
			put("tmus", c)
		}
	}
	if v := nanoValue(body, "Render Output Units (ROPs)"); v != "" {
		if c, ok := toNumber(v); ok {
			put("rops", c)
		}
	}
	if v := nanoValue(body, "Compute Units (Pipelines)"); v != "" {
		if c, ok := toNumber(v); ok {
			put("compute_units", c)
		}
	}
	if v := nanoValue(body, "Tensor Cores"); v != "" {
		if c, ok := toNumber(v); ok {
			put("tensor_cores", c)
		}
	}
	if v := nanoValue(body, "Ray-tracing Cores"); v != "" {
		if c, ok := toNumber(v); ok {
			put("rt_cores", c)
		}
	}
	if kb, ok := nanoValueKB(body, "L1 Cache", "", 1); ok {
		put("l1_cache_kb", kb)
	}
	if kb, ok := nanoValueKB(body, "L2 Cache", "", 1); ok {
		put("l2_cache_kb", kb)
	}
	if v := nanoValue(body, "Pixel Fill Rate"); v != "" {
		if c, _, ok := parseNumber(v); ok {
			put("pixel_rate_gpixels", c)
		}
	}
	if v := nanoValue(body, "Texture Fill Rate"); v != "" {
		if c, _, ok := parseNumber(v); ok {
			put("texture_rate_gtexels", c)
		}
	}
	if v := nanoValue(body, "FLOPS (FP32)"); v != "" {
		if f, ok := flops(v); ok {
			put("fp32_tflops", f)
		}
	}
	if v := nanoValue(body, "Interface"); v != "" && v != "-" {
		put("interface", v)
	}
	if v := nanoValue(body, "TGP"); v != "" {
		if c, _, ok := parseNumber(v); ok {
			put("tdp_w", c)
		}
	}
	if v := nanoValue(body, "Fabrication Process"); v != "" {
		if nm, ok := processNM(v); ok {
			put("process_nm", nm)
		}
	}
	if v := nanoValue(body, "Manufacturing"); v != "" && v != "-" {
		put("foundry", v)
	}
	if v := nanoValue(body, "Die Size"); v != "" {
		if c, _, ok := parseNumber(v); ok {
			put("die_size_mm2", c)
		}
	}
	if v := nanoValue(body, "Transistor Count"); v != "" {
		if c, ok := transistors(v); ok {
			put("transistors", c)
		}
	}
	if v := nanoValue(body, "Memory Type"); v != "" && v != "-" {
		put("memory_type", v)
	}
	if v := nanoValue(body, "Memory Size"); v != "" {
		if mb, ok := capacityMB(v); ok {
			put("memory_size_mb", mb)
		}
	}
	if v := nanoValue(body, "Memory Clock"); v != "" {
		if c, ok := clockMHz(v); ok {
			put("memory_clock_mhz", c)
		}
	}
	if v := nanoValue(body, "Effective Memory Speed"); v != "" {
		if c, ok := toNumber(v); ok {
			put("memory_speed_mts", c)
		}
	}
	if v := nanoValue(body, "Bus"); v != "" {
		if c, _, ok := parseNumber(v); ok {
			put("memory_bus_bits", c)
		}
	}
	if v := nanoValue(body, "Memory Bandwidth"); v != "" {
		if c, _, ok := parseNumber(v); ok {
			put("memory_bandwidth_gbs", c)
		}
	}
	if v := nanoValue(body, "ECC"); v != "" {
		switch strings.ToLower(v) {
		case "yes":
			put("ecc_memory", true)
		case "no":
			put("ecc_memory", false)
		}
	}

	// APIs are spread over separate rows.
	var apis []string
	for _, a := range []struct{ label, name string }{
		{"DirectX", "DirectX"}, {"Vulkan", "Vulkan"}, {"OpenGL", "OpenGL"}, {"OpenCL", "OpenCL"},
	} {
		if v := nanoValue(body, a.label); v != "" && v != "-" {
			apis = append(apis, a.name+" "+v)
		}
	}
	if len(apis) > 0 {
		put("graphics_api", apis)
	}
	return out
}
