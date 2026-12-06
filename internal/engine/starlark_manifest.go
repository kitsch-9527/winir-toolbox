package engine

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// CollectorRun records one collector invocation.
type CollectorRun struct {
	Name     string         `json:"name"`
	Params   map[string]any `json:"params,omitempty"`
	Duration int64          `json:"duration_ms"`
	Success  bool           `json:"success"`
	Rows     int            `json:"rows"`
}

// OutputRun records one output file written during a run.
type OutputRun struct {
	Path   string `json:"path"`
	Format string `json:"format"`
	Size   int    `json:"size"`
}

// RunManifest tracks all collector invocations and output files in a script run.
type RunManifest struct {
	CollectorsList []CollectorRun `json:"collectors"`
	OutputsList    []OutputRun    `json:"outputs"`
}

// NewRunManifest creates a new RunManifest.
func NewRunManifest() *RunManifest {
	return &RunManifest{
		CollectorsList: make([]CollectorRun, 0),
		OutputsList:    make([]OutputRun, 0),
	}
}

// AddCollector records a collector invocation.
func (m *RunManifest) AddCollector(name string, params map[string]any, durationMs int64, success bool, rows int) {
	m.CollectorsList = append(m.CollectorsList, CollectorRun{
		Name:     name,
		Params:   params,
		Duration: durationMs,
		Success:  success,
		Rows:     rows,
	})
}

// AddOutput records an output file.
func (m *RunManifest) AddOutput(path, format string, size int) {
	m.OutputsList = append(m.OutputsList, OutputRun{
		Path:   path,
		Format: format,
		Size:   size,
	})
}

// Collectors returns the list of collector runs.
func (m *RunManifest) Collectors() []CollectorRun {
	return m.CollectorsList
}

// Outputs returns the list of output runs.
func (m *RunManifest) Outputs() []OutputRun {
	return m.OutputsList
}

// Finalize writes manifest.json and zips the output dir — 打包单一 seam（zip+remove）。
// enrich 已迁 star（@lib:enrich，@lib:run 在 rep.write 后调用）——Go Finalize 不再做
// fileinfo_manifest.json / icons/ / change_log.json（cmd/enrich 退役）。
// removeDir=true 打包后删除输出目录（吸收 hr.finish 的清理语义）。
func (m *RunManifest) Finalize(outputDir string, removeDir bool) error {
	// Write manifest.json
	manifestPath := filepath.Join(outputDir, "manifest.json")
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal manifest: %w", err)
	}
	if err := os.WriteFile(manifestPath, data, 0644); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}

	// Zip the output directory
	if err := zipDir(outputDir, outputDir+".zip"); err != nil {
		return fmt.Errorf("zip output dir: %w", err)
	}

	if removeDir {
		if err := os.RemoveAll(outputDir); err != nil {
			return fmt.Errorf("remove output dir: %w", err)
		}
	}

	return nil
}

// zipDir creates a ZIP archive of the given directory.
// Both closes are explicit: zip.Writer.Close writes the central directory and can
// fail (disk full/IO), and that failure must reach Finalize so it does not delete
// the evidence directory after producing a truncated archive.
func zipDir(srcDir, dstPath string) error {
	f, err := os.Create(dstPath)
	if err != nil {
		return err
	}

	zw := zip.NewWriter(f)
	walkErr := filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		// 打包硬性跳过 *.part（未 rename 的 temp / 崩溃残留——非完成态）。
		if strings.HasSuffix(info.Name(), ".part") {
			return nil
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		// ZIP 条目分隔符固定为 "/"（Windows 的 filepath.Rel 返回 "\"）。
		w, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		r, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(w, r)
		closeErr := r.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})

	if err := zw.Close(); err != nil && walkErr == nil {
		walkErr = err
	}
	if err := f.Close(); err != nil && walkErr == nil {
		walkErr = err
	}
	return walkErr
}
