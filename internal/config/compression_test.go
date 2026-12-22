package config

import (
	"strconv"
	"strings"
	"testing"
)

func TestStorageCompression(t *testing.T) {
	methods := []string{"none", "snappy", "zstd-1", "zstd-3", "zstd-6", "zstd-10"}
	cases := map[string]string{"": "snappy", "storage: {data_dir: custom}": "snappy"}
	for _, method := range methods {
		cases["storage: {compression_method: "+method+"}"] = method
	}
	for body, want := range cases {
		cfg, err := LoadAgent(writeTemp(t, startupAgentYAML+body))
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Storage.CompressionMethod != want {
			t.Errorf("load %q: got %q, want %q", body, cfg.Storage.CompressionMethod, want)
		}
	}
	for _, value := range []string{"''", "' snappy'", "'snappy '", "null", "false", "ZSTD-1", "zstd-2", "zstd", "[snappy]", "private-sentinel"} {
		path := writeTemp(t, startupAgentYAML+"storage: {compression_method: "+value+"}")
		_, err := LoadAgent(path)
		requireStartupError(t, err, append([]string{strconv.Quote(path), "storage.compression_method"}, methods...)...)
		if strings.Contains(err.Error(), "private-sentinel") {
			t.Errorf("rejected input in error: %v", err)
		}
	}
	path := writeTemp(t, startupAgentYAML+"storage: {compression_method: none, compression_method: snappy}")
	_, err := LoadAgent(path)
	requireStartupError(t, err, strconv.Quote(path), "storage.compression_method", "more than once")
}
