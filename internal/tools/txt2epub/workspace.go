package txt2epub

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

var draftMu sync.Mutex

// Keep the workspace separate from account, queue and portable settings files.
func workspace(action string, payload json.RawMessage) (any, error) {
	draftMu.Lock()
	defer draftMu.Unlock()
	jobMu.Lock()
	dir := jobData
	jobMu.Unlock()
	if dir == "" {
		return nil, errors.New("未设置工作目录")
	}
	name := filepath.Join(dir, "workspace.json")
	if action == "loadWorkspace" {
		data, err := os.ReadFile(name)
		if os.IsNotExist(err) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if !json.Valid(data) {
			return nil, errors.New("草稿文件损坏，已停止自动保存")
		}
		return json.RawMessage(data), nil
	}
	if !json.Valid(payload) {
		return nil, errors.New("无法保存草稿")
	}
	f, err := os.OpenFile(filepath.Join(dir, "workspace-"+newID()+".tmp"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(payload)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return nil, err
	}
	return true, os.Rename(f.Name(), name)
}
