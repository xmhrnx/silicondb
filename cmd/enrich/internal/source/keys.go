package source

// nanoKeys limits which source values a category accepts, so a CPU page
// can't add graphics-card fields and the reverse.
func nanoKeys(category string) map[string]bool {
	cpuCommon := []string{
		"model_number", "isa", "codename", "peak_temperature_c", "unlocked_multiplier",
		"process_nm", "transistors", "die_size_mm2", "tdp_w", "socket",
		"base_clock_mhz", "boost_clock_mhz", "l1_cache_kb", "l2_cache_kb", "l3_cache_kb",
		"gpu", "gpu_clock_mhz", "gpu_boost_clock_mhz", "shading_units", "execution_units",
		"tmus", "rops",
		"max_memory_mb", "memory_channels", "memory_bandwidth_gbs", "memory_type",
		"memory_speed_mts", "ecc_memory", "pcie_version", "pcie_lanes", "instruction_sets",
		"geekbench6_single", "geekbench6_multi", "geekbench6_opencl",
		"cinebench_2024_single", "cinebench_2024_multi",
	}
	gpuKeys := []string{
		"microarchitecture", "codename", "launch_price_usd",
		"gpu_clock_mhz", "gpu_boost_clock_mhz", "shading_units", "tmus", "rops",
		"compute_units", "tensor_cores", "rt_cores", "l1_cache_kb", "l2_cache_kb",
		"pixel_rate_gpixels", "texture_rate_gtexels", "fp32_tflops",
		"interface", "tdp_w", "process_nm", "foundry", "die_size_mm2", "transistors",
		"memory_type", "memory_size_mb", "memory_clock_mhz", "memory_speed_mts",
		"memory_bus_bits", "memory_bandwidth_gbs", "ecc_memory", "graphics_api",
	}
	socKeys := []string{
		"isa", "model_number", "market", "cores", "performance_cores", "efficiency_cores",
		"core_config", "boost_clock_mhz", "l1_cache_kb", "l2_cache_kb", "l3_cache_kb",
		"process_nm", "transistors", "tdp_w", "foundry",
		"gpu", "gpu_cores", "shading_units", "compute_units", "execution_units",
		"gpu_clock_mhz", "gpu_architecture", "fp32_tflops", "graphics_api",
		"memory_type", "memory_speed_mts", "memory_bandwidth_gbs", "max_memory_mb",
		"memory_channels", "memory_bus_bits", "modem", "connectivity",
		"geekbench6_single", "geekbench6_multi",
	}
	var keys []string
	switch category {
	case "gpu":
		keys = gpuKeys
	case "soc":
		keys = socKeys
	case "cpu", "apu":
		keys = cpuCommon
	}
	m := make(map[string]bool, len(keys))
	for _, k := range keys {
		m[k] = true
	}
	return m
}
