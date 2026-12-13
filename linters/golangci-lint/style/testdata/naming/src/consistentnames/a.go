package consistentnames

import "strings"

type DB struct{}

func open(db *DB) {}

func query(database *DB) {} // want "parameter of type consistentnames.DB is named database here but db in open, as 1 of the package.s 2 such parameters are; use one name for one concept"

func reopen(db DB, _ *DB) {}

func build(builder *strings.Builder) {}

func write(b *strings.Builder) {}

type Store interface{ Get() }

func load(store Store) {}

func save(s Store) {}

func plain(n int, err error) {}

func other(e error) {}

func unnamed(*DB) {}

// Two values of one type in one scope need different names for their roles,
// so such parameters neither set nor break the package's name.
type Range struct{}

func (r *Range) Contains(input Range) bool { return true }

func (r Range) Merge(input Range) (merged Range) { return r }

func union(left, right Range) {}

func split(at int) (left Range, right Range) { return }

func describe(r Range) {}

func widen(span Range) {} // want "parameter of type consistentnames.Range is named span here but r in describe, as 1 of the package.s 2 such parameters are; use one name for one concept"

func swap(r Range) (Range, Range) { return r, r }
func blankOnly(_ *DB)             {}

// A name that adds a role to the first name still names the concept the
// same way, in either order.
type Cluster struct{}

func pause(cluster Cluster) {}

func target(targetCluster Cluster) {}

func resume(sourceCluster Cluster) {}

func drain(clusterName Cluster) {} // want "parameter of type consistentnames.Cluster is named clusterName here but cluster in pause"

type MutableState struct{}

func rebuild(currentMutableState *MutableState) {}

func serialize(mutableState *MutableState) {}

func persist(ms *MutableState) {} // want "parameter of type consistentnames.MutableState is named ms here but currentMutableState in rebuild"

// Two names that qualify the type's name, or its ending, with different
// roles name one concept in different roles.
type VersionedTransition struct{}

func refresh(minVersionedTransition *VersionedTransition) {}

func applyTransition(currentVersionedTransition *VersionedTransition) {}

func compare(nextTransition *VersionedTransition) {}

func replay(versionedTransition *VersionedTransition) {}

func restore(oldVersion *VersionedTransition) {} // want "parameter of type consistentnames.VersionedTransition is named oldVersion here but minVersionedTransition in refresh"

func trim(transition *VersionedTransition) {}

func mark(minTransition *VersionedTransition) {} // want "named minTransition here but minVersionedTransition in refresh"

type ExecutionInfo struct{}

func record(parentExecutionInfo *ExecutionInfo) {}

func link(parentInfo *ExecutionInfo) {} // want "named parentInfo here but parentExecutionInfo in record"

func spawn(childInfo *ExecutionInfo) {}

type Entry struct{}

func lookup(namespaceEntry *Entry) {}

func cache(nsEntry *Entry) {} // want "named nsEntry here but namespaceEntry in lookup"

func evict(execEntry *Entry) {}

func drop(nameEntry *Entry) {} // want "named nameEntry here but namespaceEntry in lookup"

type Slot struct{}

func fillSlot(fooCacheSlot *Slot) {}

func flush(barCacheSlot *Slot) {}

// The shared ending must end the type's name: ownerSlot and keySlot are not
// roles of a Pool.
type Pool struct{}

func growPool(ownerSlot *Pool) {}

func shrink(keySlot *Pool) {} // want "named keySlot here but ownerSlot in growPool"
