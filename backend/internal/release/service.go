package release

import (
	"fmt"
	"strings"
	"time"
)

type VersionInfo struct {
	Version   string
	CommitSHA string
}

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Build(gitopsCommit string) VersionInfo {
	short := shortSHA(gitopsCommit)
	version := fmt.Sprintf("v0.1.%d", time.Now().Unix())
	if short != "" {
		version = fmt.Sprintf("%s-%s", version, short)
	}
	return VersionInfo{Version: version, CommitSHA: short}
}

func shortSHA(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 7 {
		return v[:7]
	}
	return v
}
