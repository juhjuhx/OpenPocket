package main

// R34-EVIDENCE / RG-R34-06: observe the running bridge binary's own digest and
// build identity. These are facts about THIS process, not values copied from a
// packaging lock: a lock can pin bytes that are not what is executing.

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"runtime/debug"
)

// observedBinaryIdentity hashes os.Executable() and reads Go build info. It
// returns empty strings when the host denies the read; callers must report
// those as not-measured rather than infer a version from configuration.
func observedBinaryIdentity() (digest, version string) {
	exe, err := os.Executable()
	if err != nil {
		return "", ""
	}
	f, err := os.Open(exe)
	if err != nil {
		return "", ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", ""
	}
	digest = hex.EncodeToString(h.Sum(nil))

	if bi, ok := debug.ReadBuildInfo(); ok && bi != nil {
		version = bi.Main.Version
		for _, s := range bi.Settings {
			if s.Key == "vcs.revision" && s.Value != "" {
				version = s.Value
				break
			}
		}
	}
	return digest, version
}
