package provisionner

import (
	"context"

	"k8s.io/client-go/kubernetes"
)

type Store interface {
	Read(ctx context.Context) (*State, error)
	Update(ctx context.Context, state State) error
}

type FileStateStore struct {
	path string
}

func (f *FileStateStore) Read(_ context.Context) (*State, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (f *FileStateStore) Update(_ context.Context, state State) error {
	_ = "STUB: not implemented"
	return nil
}

var _ Store = (*FileStateStore)(nil)

func NewFileStore(path string) *FileStateStore { _ = "STUB: not implemented"; return nil }

type K8sConfigMapStore struct {
	client        *kubernetes.Clientset
	namespace     string
	configMapName string
}

func (k *K8sConfigMapStore) Read(ctx context.Context) (*State, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (k *K8sConfigMapStore) Update(ctx context.Context, state State) error {
	_ = "STUB: not implemented"
	return nil
}

var _ Store = (*K8sConfigMapStore)(nil)

func NewK8SConfigMapStore(namespace, configMapName string) (*K8sConfigMapStore, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type inMemoryStore struct {
	state State
}

func (i *inMemoryStore) Read(_ context.Context) (*State, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (i *inMemoryStore) Update(_ context.Context, state State) error {
	_ = "STUB: not implemented"
	return nil
}

var _ Store = (*inMemoryStore)(nil)

func NewInMemoryStore() *inMemoryStore { _ = "STUB: not implemented"; return nil }
