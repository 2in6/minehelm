package server

import (
	"bufio"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"minehelm/internal/netutil"
	"minehelm/internal/store"
)

type Provider struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Versions []string `json:"versions"`
	Note     string   `json:"note,omitempty"`
}

var (
	catalogMu    sync.Mutex
	catalogCache []Provider
	catalogAt    time.Time
	versionRE    = regexp.MustCompile(`^[0-9A-Za-z._-]+$`)
)

var httpClient = &http.Client{Timeout: 45 * time.Second}

func Catalog(ctx context.Context) ([]Provider, error) {
	catalogMu.Lock()
	if time.Since(catalogAt) < 10*time.Minute && len(catalogCache) > 0 {
		out := catalogCache
		catalogMu.Unlock()
		return out, nil
	}
	catalogMu.Unlock()

	var (
		vanilla, paper, purpur, fabric, forge, neo []string
		wg                                         sync.WaitGroup
	)
	wg.Add(6)
	go func() { defer wg.Done(); vanilla, _ = vanillaVersions(ctx) }()
	go func() { defer wg.Done(); paper, _ = paperVersions(ctx) }()
	go func() { defer wg.Done(); purpur, _ = purpurVersions(ctx) }()
	go func() { defer wg.Done(); fabric, _ = fabricVersions(ctx) }()
	go func() { defer wg.Done(); forge, _ = forgeVersions(ctx) }()
	go func() { defer wg.Done(); neo, _ = neoforgeVersions(ctx) }()
	wg.Wait()

	out := []Provider{
		{ID: "paper", Name: "paper", Versions: paper, Note: "plugins, high performance"},
		{ID: "vanilla", Name: "vanilla", Versions: vanilla, Note: "official mojang server"},
		{ID: "fabric", Name: "fabric", Versions: fabric, Note: "lightweight mod loader"},
		{ID: "purpur", Name: "purpur", Versions: purpur, Note: "paper fork with extra settings"},
		{ID: "forge", Name: "forge", Versions: forge, Note: "classic mod loader, installer"},
		{ID: "neoforge", Name: "neoforge", Versions: neo, Note: "modern mod loader, installer"},
		{ID: "custom", Name: "custom jar", Versions: []string{}, Note: "upload your own server.jar"},
	}
	for i := range out {
		if out[i].Versions == nil {
			out[i].Versions = []string{}
		}
	}
	catalogMu.Lock()
	catalogCache = out
	catalogAt = time.Now()
	catalogMu.Unlock()
	return out, nil
}

func Install(ctx context.Context, dataDir string, sv *store.Server, logf func(string)) error {
	dir := filepath.Join(dataDir, "servers", sv.ID, "server")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "eula.txt"), []byte("eula=true\n"), 0o644); err != nil {
		return err
	}
	if err := writeProperties(dir, sv); err != nil {
		return err
	}
	if sv.Provider == "custom" {
		return nil
	}
	if !versionRE.MatchString(sv.Version) {
		return errors.New("invalid version")
	}

	var url string
	switch sv.Provider {
	case "paper":
		url = paperURL(ctx, sv.Version)
	case "vanilla":
		url = vanillaURL(ctx, sv.Version)
	case "fabric":
		url = fabricURL(ctx, sv.Version)
	case "purpur":
		url = "https://api.purpurmc.org/v2/purpur/" + sv.Version + "/latest/download"
	case "forge":
		return installForge(ctx, dir, sv.Version, sv.JavaPath, logf)
	case "neoforge":
		return installNeoForge(ctx, dir, sv.Version, sv.JavaPath, logf)
	default:
		return errors.New("unsupported provider")
	}
	if url == "" {
		return errors.New("could not find a download for that version")
	}
	logf("downloading " + url)
	if err := download(ctx, url, filepath.Join(dir, "server.jar")); err != nil {
		return err
	}
	logf("download complete")
	return nil
}

func writeProperties(dir string, sv *store.Server) error {
	path := filepath.Join(dir, "server.properties")
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	ip := ""
	if sv.NetworkMode == "local" {
		ip = "127.0.0.1"
	} else {
		ip = netutil.FirstPrivateIPv4()
	}
	content := strings.Join([]string{
		"#minehelm generated",
		"server-port=" + fmt.Sprint(sv.Port),
		"server-ip=" + ip,
		"motd=" + sv.Name,
		"online-mode=true",
		"max-players=20",
		"view-distance=10",
		"simulation-distance=10",
		"enable-command-block=true",
		"enable-rcon=false",
		"sync-chunk-writes=true",
		"",
	}, "\n")
	return os.WriteFile(path, []byte(content), 0o644)
}

func download(ctx context.Context, url, dest string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "minehelm/0.1")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned %s", resp.Status)
	}
	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dest)
}

func getJSON(ctx context.Context, url string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "minehelm/0.1")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("request returned %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

type vanillaManifest struct {
	Versions []struct {
		ID   string `json:"id"`
		Type string `json:"type"`
		URL  string `json:"url"`
	} `json:"versions"`
}

func vanillaManifestData(ctx context.Context) (*vanillaManifest, error) {
	var m vanillaManifest
	err := getJSON(ctx, "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json", &m)
	return &m, err
}

func vanillaVersions(ctx context.Context) ([]string, error) {
	m, err := vanillaManifestData(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, v := range m.Versions {
		if v.Type == "release" {
			out = append(out, v.ID)
		}
	}
	return out, nil
}

func vanillaURL(ctx context.Context, version string) string {
	m, err := vanillaManifestData(ctx)
	if err != nil {
		return ""
	}
	for _, v := range m.Versions {
		if v.ID != version {
			continue
		}
		var detail struct {
			Downloads struct {
				Server struct {
					URL string `json:"url"`
				} `json:"server"`
			} `json:"downloads"`
		}
		if getJSON(ctx, v.URL, &detail) != nil {
			return ""
		}
		return detail.Downloads.Server.URL
	}
	return ""
}

type paperVersionsResponse struct {
	Versions []struct {
		Version struct {
			ID string `json:"id"`
		} `json:"version"`
	} `json:"versions"`
}

func paperVersions(ctx context.Context) ([]string, error) {
	var v paperVersionsResponse
	if err := getJSON(ctx, "https://fill.papermc.io/v3/projects/paper/versions", &v); err != nil {
		return nil, err
	}
	var out []string
	for _, item := range v.Versions {
		id := item.Version.ID
		if id == "" || strings.Contains(id, "-rc") || strings.Contains(id, "-pre") {
			continue
		}
		out = append(out, id)
	}
	return out, nil
}

func paperURL(ctx context.Context, version string) string {
	var builds []struct {
		ID        int    `json:"id"`
		Channel   string `json:"channel"`
		Downloads map[string]struct {
			URL string `json:"url"`
		} `json:"downloads"`
	}
	if err := getJSON(ctx, "https://fill.papermc.io/v3/projects/paper/versions/"+version+"/builds", &builds); err != nil || len(builds) == 0 {
		return ""
	}
	chosen := builds[0]
	for _, b := range builds {
		if b.Channel == "STABLE" {
			chosen = b
			break
		}
	}
	if d, ok := chosen.Downloads["server:default"]; ok {
		return d.URL
	}
	return ""
}

type purpurVersionsResponse struct {
	Versions []string `json:"versions"`
}

func purpurVersions(ctx context.Context) ([]string, error) {
	var v purpurVersionsResponse
	if err := getJSON(ctx, "https://api.purpurmc.org/v2/purpur", &v); err != nil {
		return nil, err
	}
	for i, j := 0, len(v.Versions)-1; i < j; i, j = i+1, j-1 {
		v.Versions[i], v.Versions[j] = v.Versions[j], v.Versions[i]
	}
	return v.Versions, nil
}

type fabricGameVersion struct {
	Version string `json:"version"`
	Stable  bool   `json:"stable"`
}

func fabricVersions(ctx context.Context) ([]string, error) {
	var v []fabricGameVersion
	if err := getJSON(ctx, "https://meta.fabricmc.net/v2/versions/game", &v); err != nil {
		return nil, err
	}
	var out []string
	for _, item := range v {
		if item.Stable {
			out = append(out, item.Version)
		}
	}
	return out, nil
}

func fabricURL(ctx context.Context, version string) string {
	var loaders []struct {
		Loader struct {
			Version string `json:"version"`
			Stable  bool   `json:"stable"`
		} `json:"loader"`
	}
	if err := getJSON(ctx, "https://meta.fabricmc.net/v2/versions/loader", &loaders); err != nil {
		return ""
	}
	loader := ""
	for _, l := range loaders {
		if l.Loader.Stable {
			loader = l.Loader.Version
			break
		}
	}
	if loader == "" && len(loaders) > 0 {
		loader = loaders[0].Loader.Version
	}
	if loader == "" {
		return ""
	}
	return fmt.Sprintf("https://meta.fabricmc.net/v2/versions/loader/%s/%s/server/jar", version, loader)
}

type forgePromotions struct {
	Promos map[string]string `json:"promos"`
}

func forgePromos(ctx context.Context) (map[string]string, error) {
	var data forgePromotions
	if err := getJSON(ctx, "https://files.minecraftforge.net/net/minecraftforge/forge/promotions_slim.json", &data); err != nil {
		return nil, err
	}
	if data.Promos == nil {
		return nil, errors.New("could not read forge promotions")
	}
	return data.Promos, nil
}

func forgeVersions(ctx context.Context) ([]string, error) {
	promos, err := forgePromos(ctx)
	if err != nil {
		return nil, err
	}
	vanilla, _ := vanillaVersions(ctx)
	var out []string
	for _, v := range vanilla {
		if _, ok := promos[v+"-recommended"]; ok {
			out = append(out, v)
			continue
		}
		if _, ok := promos[v+"-latest"]; ok {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		var keys []string
		for k := range promos {
			if strings.HasSuffix(k, "-recommended") {
				keys = append(keys, strings.TrimSuffix(k, "-recommended"))
			}
		}
		sort.Sort(sort.Reverse(sort.StringSlice(keys)))
		out = keys
	}
	return out, nil
}

func forgeInstallerURL(ctx context.Context, mc string) string {
	promos, err := forgePromos(ctx)
	if err != nil {
		return ""
	}
	build := promos[mc+"-recommended"]
	if build == "" {
		build = promos[mc+"-latest"]
	}
	if build == "" {
		return ""
	}
	version := mc + "-" + build
	return fmt.Sprintf("https://maven.minecraftforge.net/net/minecraftforge/forge/%s/forge-%s-installer.jar", version, version)
}

type mavenMetadata struct {
	Versioning struct {
		Versions struct {
			Version []string `xml:"version"`
		} `xml:"versions"`
	} `xml:"versioning"`
}

func neoforgeMetadata(ctx context.Context) (*mavenMetadata, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://maven.neoforged.net/releases/net/neoforged/neoforge/maven-metadata.xml", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "minehelm/0.1")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("request returned %s", resp.Status)
	}
	var meta mavenMetadata
	if err := xml.NewDecoder(resp.Body).Decode(&meta); err != nil {
		return nil, err
	}
	return &meta, nil
}

func mcFromNeo(version string) string {
	parts := strings.Split(version, ".")
	if len(parts) < 3 {
		return ""
	}
	major, minor := parts[0], parts[1]
	if major == "" || minor == "" {
		return ""
	}
	if minor == "0" {
		return "1." + major
	}
	return "1." + major + "." + minor
}

func neoforgeVersions(ctx context.Context) ([]string, error) {
	meta, err := neoforgeMetadata(ctx)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, v := range meta.Versioning.Versions.Version {
		mc := mcFromNeo(v)
		if mc != "" {
			seen[mc] = true
		}
	}
	vanilla, _ := vanillaVersions(ctx)
	var out []string
	for _, v := range vanilla {
		if seen[v] {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		for mc := range seen {
			out = append(out, mc)
		}
		sort.Sort(sort.Reverse(sort.StringSlice(out)))
	}
	return out, nil
}

func neoforgeVersionFor(ctx context.Context, mc string) string {
	meta, err := neoforgeMetadata(ctx)
	if err != nil {
		return ""
	}
	parts := strings.Split(mc, ".")
	if len(parts) < 2 {
		return ""
	}
	minor := "0"
	if len(parts) > 2 {
		minor = parts[2]
	}
	prefix := parts[1] + "." + minor + "."
	var candidates []string
	for _, v := range meta.Versioning.Versions.Version {
		if strings.HasPrefix(v, prefix) {
			candidates = append(candidates, v)
		}
	}
	if len(candidates) == 0 {
		return ""
	}
	sort.Strings(candidates)
	return candidates[len(candidates)-1]
}

func installForge(ctx context.Context, dir, mc, javaPath string, logf func(string)) error {
	url := forgeInstallerURL(ctx, mc)
	if url == "" {
		return errors.New("no forge installer for that version")
	}
	return runInstaller(ctx, dir, javaPath, url, logf)
}

func installNeoForge(ctx context.Context, dir, mc, javaPath string, logf func(string)) error {
	nv := neoforgeVersionFor(ctx, mc)
	if nv == "" {
		return errors.New("no neoforge installer for that version")
	}
	url := fmt.Sprintf("https://maven.neoforged.net/releases/net/neoforged/neoforge/%s/neoforge-%s-installer.jar", nv, nv)
	return runInstaller(ctx, dir, javaPath, url, logf)
}

func runInstaller(ctx context.Context, dir, javaPath, url string, logf func(string)) error {
	if javaPath == "" {
		javaPath = "java"
	}
	installer := filepath.Join(dir, "installer.jar")
	logf("downloading installer")
	if err := download(ctx, url, installer); err != nil {
		return err
	}
	logf("running installer, this can take a few minutes")
	cmd := exec.CommandContext(ctx, javaPath, "-jar", installer, "--installServer")
	cmd.Dir = dir
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go scanLog(stdout, logf, &wg)
	go scanLog(stderr, logf, &wg)
	err = cmd.Wait()
	wg.Wait()
	if err != nil {
		return fmt.Errorf("installer failed: %w", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "run.sh")); err != nil {
		return errors.New("installer finished but run.sh was not created")
	}
	_ = WriteJVMArgs(dir, 2048)
	_ = os.Remove(installer)
	return nil
}

func scanLog(r io.Reader, logf func(string), wg *sync.WaitGroup) {
	defer wg.Done()
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		logf(sc.Text())
	}
}
