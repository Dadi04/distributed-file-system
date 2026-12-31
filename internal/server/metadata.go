package server

import (
	"path"
	"projekat/internal/protocol"
	"sort"
	"strings"
	"sync"
)

type BlockMeta struct {
	ID   string
	Size int64
	Hash string
}

type Node struct {
	IsDir    bool
	Children map[string]*Node
	Blocks   []BlockMeta
}

func (n *Node) FileSize() int64 {
	if n.IsDir {
		return 0
	}
	var total int64
	for _, b := range n.Blocks {
		total += b.Size
	}
	return total
}

type DirEntry struct {
	Name  string
	IsDir bool
	Size  int64
}

type MetadataStore struct {
	mutex sync.RWMutex
	root  *Node
}

func NewMetadataStore() *MetadataStore {
	return &MetadataStore{
		root: &Node{
			IsDir:    true,
			Children: make(map[string]*Node),
		},
	}
}

func (s *MetadataStore) Mkdir(p string) error {
	if !protocol.IsValidPath(p) {
		return &protocol.ProtocolError{Code: protocol.ErrBadRequest, Message: "invalid path"}
	}
	if p == "/" {
		return &protocol.ProtocolError{Code: protocol.ErrConflict, Message: "root already exists"}
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	parentPath, name := splitParentAndName(p)
	parent, ok := s.lookupLocked(parentPath)
	if !ok {
		return &protocol.ProtocolError{Code: protocol.ErrNotFound, Message: "parent dir not found"}
	}
	if !parent.IsDir {
		return &protocol.ProtocolError{Code: protocol.ErrConflict, Message: "parent is not a directory"}
	}

	_, exists := parent.Children[name]
	if exists {
		return &protocol.ProtocolError{Code: protocol.ErrConflict, Message: "path already exists"}
	}

	parent.Children[name] = &Node{
		IsDir:    true,
		Children: make(map[string]*Node),
	}
	return nil
}

func (s *MetadataStore) Ls(p string) ([]DirEntry, error) {
	if !protocol.IsValidPath(p) {
		return nil, &protocol.ProtocolError{Code: protocol.ErrBadRequest, Message: "invalid path"}
	}

	s.mutex.RLock()
	defer s.mutex.RUnlock()

	node, ok := s.lookupLocked(p)
	if !ok {
		return nil, &protocol.ProtocolError{Code: protocol.ErrNotFound, Message: "path not found"}
	}
	if !node.IsDir {
		return nil, &protocol.ProtocolError{Code: protocol.ErrConflict, Message: "expected directory"}
	}

	entries := make([]DirEntry, 0, len(node.Children))
	for name, child := range node.Children {
		entries = append(entries, DirEntry{
			Name:  name,
			IsDir: child.IsDir,
			Size:  child.FileSize(),
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name < entries[j].Name
	})
	return entries, nil
}

func (s *MetadataStore) Rm(p string) error {
	if !protocol.IsValidPath(p) {
		return &protocol.ProtocolError{Code: protocol.ErrBadRequest, Message: "invalid path"}
	}
	if p == "/" {
		return &protocol.ProtocolError{Code: protocol.ErrConflict, Message: "cannot remove root dir"}
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	parentPath, name := splitParentAndName(p)
	parent, ok := s.lookupLocked(parentPath)
	if !ok || !parent.IsDir {
		return &protocol.ProtocolError{Code: protocol.ErrNotFound, Message: "path not found"}
	}
	target, exists := parent.Children[name]
	if !exists {
		return &protocol.ProtocolError{Code: protocol.ErrNotFound, Message: "path not found"}
	}
	if target.IsDir && len(target.Children) > 0 {
		return &protocol.ProtocolError{Code: protocol.ErrConflict, Message: "directory not empty"}
	}

	delete(parent.Children, name)
	return nil
}

func (s *MetadataStore) Mv(oldPath, newPath string) error {
	if !protocol.IsValidPath(oldPath) || !protocol.IsValidPath(newPath) {
		return &protocol.ProtocolError{Code: protocol.ErrBadRequest, Message: "invalid path"}
	}
	if oldPath == "/" || newPath == "/" {
		return &protocol.ProtocolError{Code: protocol.ErrConflict, Message: "cannot move root dir"}
	}
	if newPath == oldPath || strings.HasPrefix(newPath, oldPath+"/") {
		return &protocol.ProtocolError{Code: protocol.ErrConflict, Message: "new path cannot be the same or within the old one"}
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	oldParentPath, oldName := splitParentAndName(oldPath)
	oldParent, ok := s.lookupLocked(oldParentPath)
	if !ok || !oldParent.IsDir {
		return &protocol.ProtocolError{Code: protocol.ErrNotFound, Message: "old parent path not found"}
	}
	node, exists := oldParent.Children[oldName]
	if !exists {
		return &protocol.ProtocolError{Code: protocol.ErrNotFound, Message: "old path not found"}
	}

	newParentPath, newName := splitParentAndName(newPath)
	newParent, ok := s.lookupLocked(newParentPath)
	if !ok {
		return &protocol.ProtocolError{Code: protocol.ErrNotFound, Message: "new parent path not found"}
	}
	if !newParent.IsDir {
		return &protocol.ProtocolError{Code: protocol.ErrConflict, Message: "new parent path is not a directory"}
	}
	_, exists = newParent.Children[newName]
	if exists {
		return &protocol.ProtocolError{Code: protocol.ErrConflict, Message: "new path already exists"}
	}

	delete(oldParent.Children, oldName)
	newParent.Children[newName] = node
	return nil
}

func splitParentAndName(p string) (string, string) {
	dir, file := path.Split(p)
	if dir != "/" {
		dir = strings.TrimSuffix(dir, "/")
	}
	return dir, file
}

func (s *MetadataStore) lookupLocked(p string) (*Node, bool) {
	if p == "/" {
		return s.root, true
	}
	curr := s.root
	for _, seg := range strings.Split(p[1:], "/") {
		if !curr.IsDir {
			return nil, false
		}
		next, ok := curr.Children[seg]
		if !ok {
			return nil, false
		}
		curr = next
	}
	return curr, true
}
