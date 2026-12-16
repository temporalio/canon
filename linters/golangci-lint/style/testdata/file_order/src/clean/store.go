package clean

func NewMemoryStore() Record { return &memoryStore{} }

func (memoryStore) Save() {}
