package random

import (
	"fmt"
	"math/rand"
	"sync/atomic"
	"time"

	blocks "github.com/ipfs/go-block-format"
	"github.com/ipfs/go-cid"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/multiformats/go-multiaddr"
	"github.com/multiformats/go-multicodec"
	"github.com/multiformats/go-multihash"
)

var (
	initSeed     int64
	globalSeed   atomic.Int64
	globalSeqGen atomic.Uint64
)

const (
	minTcpPort = 1024
	maxTcpPort = 65535
)

func init() {
	SetSeed(time.Now().UTC().UnixNano())
}

// Returns the initial seed used for the pseudo-random number generator, or the
// most recent value set by SetSeed.
func Seed() int64 {
	return initSeed
}

// Sets the seed for the pseudo-random number generator. Calling
// SetSeed(Seed()) each time before generating random items will cause items
// with the same values to be generated.
func SetSeed(seed int64) {
	initSeed = seed
	globalSeed.Store(seed)
	rng := rand.New(rand.NewSource(seed))
	globalSeqGen.Store(rng.Uint64())
}

// Random contains its own pseudo-random source. The same Random instance must
// not be used concurrently. Create separate Random instances for use in
// concurrent goroutines.
type Random struct {
	*rand.Rand
}

// New returns a new Random instance that contains its own pseudo-random
// number source, seeded with the next value of a global sequence.
func New() *Random {
	return NewSeeded(globalSeed.Add(1))
}

// NewSeeded returns a new Random instance that contains its own pseudo-random
// number source seeded with the specified value.
func NewSeeded(seed int64) *Random {
	return &Random{
		Rand: rand.New(rand.NewSource(seed)),
	}
}

// Addrs returns a slice of n random unique IPv4 addresses.
func (r *Random) Addrs(n int) []string {
	addrs := make([]string, n)
	addrSet := make(map[string]struct{}, n)
	for i := 0; i < n; i++ {
		addr := fmt.Sprintf("/ip4/%d.%d.%d.%d/tcp/%d", r.Intn(254)+1, r.Intn(254)+1, r.Intn(254)+1, r.Intn(254)+1, r.Intn(maxTcpPort-minTcpPort)+minTcpPort)
		if _, ok := addrSet[addr]; ok {
			i--
			continue
		}
		addrs[i] = addr
	}
	return addrs
}

// DnsAddrs returns a slice of n random unique DNS addresses in the format
// "xxxxxxxx.example.com:port".
func (r *Random) DnsAddrs(n int) []string {
	const nameLen = 8
	addrs := make([]string, n)
	addrSet := make(map[string]struct{}, n)
	for i := 0; i < n; i++ {
		addr := fmt.Sprintf("/dns4/%s.example.com/tcp/%d", r.Name(nameLen), r.Intn(maxTcpPort-minTcpPort)+minTcpPort)
		if _, ok := addrSet[addr]; ok {
			i--
			continue
		}
		addrs[i] = addr
	}
	return addrs
}

// BlocksOfSize generates a slice of blocks of the specified byte size.
func (r *Random) BlocksOfSize(n int, size int) []blocks.Block {
	genBlocks := make([]blocks.Block, n)
	for i := range n {
		genBlocks[i] = blocks.NewBlock(r.Bytes(size))
	}
	return genBlocks
}

// Bytes returns a byte array of the given size with random values.
func (r *Random) Bytes(n int) []byte {
	data := make([]byte, n)
	r.Read(data)
	return data
}

// Cids returns a slice of n random unique CIDs.
func (r *Random) Cids(n int) []cid.Cid {
	cids := make([]cid.Cid, 0, n)
	for len(cids) < n {
		var b [32]byte
		r.Read(b[:])
		h, err := multihash.Encode(b[:], multihash.SHA2_256)
		if err != nil {
			panic(err)
		}
		cids = append(cids, cid.NewCidV1(uint64(multicodec.DagJson), h))
	}
	return cids
}

// Identity returns a random unique peer ID, private key, and public key.
func (r *Random) Identity() (peer.ID, crypto.PrivKey, crypto.PubKey) {
	privKey, pubKey, err := crypto.GenerateKeyPairWithReader(crypto.Ed25519, 256, r)
	if err != nil {
		panic(err)
	}
	peerID, err := peer.IDFromPublicKey(pubKey)
	if err != nil {
		panic(err)
	}
	return peerID, privKey, pubKey
}

// Multiaddrs returns a slice of n random unique Multiaddrs with ipv4 addresses.
func (r *Random) Multiaddrs(n int) []multiaddr.Multiaddr {
	return addrsToMultiaddrs(r.Addrs(n))
}

// DnsMultiaddrs returns a slice of n random unique Multiaddrs with dns addresses.
func (r *Random) DnsMultiaddrs(n int) []multiaddr.Multiaddr {
	return addrsToMultiaddrs(r.DnsAddrs(n))
}

// HttpMultiaddrs returns a slice of n random unique Multiaddrs with ipv4
// addresses and http protocol.
func (r *Random) HttpMultiaddrs(n int) []multiaddr.Multiaddr {
	return addrsToHttpMultiaddrs(r.Addrs(n))
}

// HttpDnsMultiaddrs returns a slice of n random unique Multiaddrs with dns
// addresses and http protocol.
func (r *Random) HttpDnsMultiaddrs(n int) []multiaddr.Multiaddr {
	return addrsToHttpMultiaddrs(r.DnsAddrs(n))
}

// Multihashes returns a slice of n random unique Multihashes.
func (r *Random) Multihashes(n int) []multihash.Multihash {
	mhashes := make([]multihash.Multihash, 0, n)
	for len(mhashes) < n {
		var b [32]byte
		r.Read(b[:])
		h, err := multihash.Encode(b[:], multihash.SHA2_256)
		if err != nil {
			panic(err.Error())
		}
		mhashes = append(mhashes, h)
	}
	return mhashes
}

// Name returns a string of n random lower-alphanumeric characters.
func (r *Random) Name(size int) string {
	const alphanum = "abcdefghijklmnopqrstuvwxyz0123456789"

	if size <= 0 {
		return ""
	}
	src := make([]byte, size)
	r.Read(src)
	for i := range src {
		src[i] = alphanum[src[i]%36]
	}
	return string(src)
}

// NameSize returns a string of random lower-alphanumeric characters, having a
// random size of at least minSize and at most maxSize.
func (r *Random) NameSize(minSize, maxSize int) string {
	if minSize > maxSize {
		minSize, maxSize = maxSize, minSize
	}
	sizeDiff := maxSize - minSize
	size := minSize
	if sizeDiff != 0 {
		size += r.Intn(sizeDiff + 1)
	}
	return r.Name(size)
}

// Peers returns a slice of n random peer IDs.
func (r *Random) Peers(n int) []peer.ID {
	peerIDs := make([]peer.ID, n)
	for i := range n {
		_, publicKey, err := crypto.GenerateEd25519Key(r)
		if err != nil {
			panic(err)
		}
		peerID, err := peer.IDFromPublicKey(publicKey)
		if err != nil {
			panic(err)
		}
		peerIDs[i] = peerID
	}
	return peerIDs
}

// AddrInfos returns a slice AddrInfo with numPeers elements. Each AddrInfo has
// a unique ID and numAddrs Addresses. The multiaddrs are ipv4 addresses.
func (r *Random) AddrInfos(numPeers, numAddrs int) []peer.AddrInfo {
	return r.addrInfos(numPeers, numAddrs, r.Multiaddrs)
}

// DnsAddrInfos returns a slice AddrInfo with numPeers elements. Each AddrInfo
// has a unique ID and numAddrs Addresses. The multiaddrs are dns addresses.
func (r *Random) DnsAddrInfos(numPeers, numAddrs int) []peer.AddrInfo {
	return r.addrInfos(numPeers, numAddrs, r.DnsMultiaddrs)
}

// HttpAddrInfos returns a slice AddrInfo with numPeers elements. Each AddrInfo
// has a unique ID and numAddrs Addresses. The multiaddrs are ipv4 addresses
// with http protocol
func (r *Random) HttpAddrInfos(numPeers, numAddrs int) []peer.AddrInfo {
	return r.addrInfos(numPeers, numAddrs, r.HttpMultiaddrs)
}

// HttpDnsAddrInfos returns a slice AddrInfo with numPeers elements. Each
// AddrInfo has a unique ID and numAddrs Addresses. The multiaddrs are dns
// addresses with http protocol.
func (r *Random) HttpDnsAddrInfos(numPeers, numAddrs int) []peer.AddrInfo {
	return r.addrInfos(numPeers, numAddrs, r.HttpDnsMultiaddrs)
}

func (r *Random) addrInfos(numPeers, numAddrs int, multiaddrsFunc func(int) []multiaddr.Multiaddr) []peer.AddrInfo {
	peerIDs := r.Peers(numPeers)
	addrInfos := make([]peer.AddrInfo, numPeers)
	for i := range numPeers {
		addrInfos[i] = peer.AddrInfo{
			ID:    peerIDs[i],
			Addrs: multiaddrsFunc(numAddrs),
		}
	}
	return addrInfos
}

// Sequence returns a series of monotonically increasing numbers, starting at
// the next unique global sequence value. Any current calls to Sequence will
// not generate any overlapping values.
//
// The sequence numbers themselves are not random, only the global starting
// value of the sequence numbers is random. This ensures that all sequences
// generated within a test are unique, assuming < 2^64 values are generated,
// but start out at a random value.
func Sequence(n int) []uint64 {
	if n == 1 {
		return []uint64{globalSeqGen.Add(1)}
	}
	seq := make([]uint64, n)
	seqVal := globalSeqGen.Add(uint64(n)) - uint64(n-1)
	for i := range n {
		seq[i] = seqVal + uint64(i)
	}
	return seq
}

// SequenceNext returns the next unique global sequence value. This is
// equivalent to Sequence(1)[0].
func SequenceNext() uint64 {
	return globalSeqGen.Add(1)
}

// NewRand returns a new pseudo-random number source, seeded with the next
// value of a global sequence. The returned Rand instance must not be used
// concurrently.
func NewRand() *rand.Rand {
	return New().Rand
}

// NewSeededRand returns a new pseudo-random number source seeded with the
// specified value. The returned Rand instance must not be used concurrently.
func NewSeededRand(seed int64) *rand.Rand {
	return NewSeeded(seed).Rand
}

// Addrs returns a slice of n random unique IPv4 addresses.
//
// Creates its own random source; safe for concurrent use.
func Addrs(n int) []string {
	return New().Addrs(n)
}

// DnsAddrs returns a slice of n random unique DNS addresses in the format
// "xxxxxxxx.example.com:port".
//
// Creates its own random source; safe for concurrent use.
func DnsAddrs(n int) []string {
	return New().DnsAddrs(n)
}

// BlocksOfSize generates a slice of blocks of the specified byte size.
//
// Creates its own random source; safe for concurrent use.
func BlocksOfSize(n int, size int) []blocks.Block {
	return New().BlocksOfSize(n, size)
}

// Bytes returns a byte array of the given size with random values.
//
// Creates its own random source; safe for concurrent use.
func Bytes(n int) []byte {
	return New().Bytes(n)
}

// Cids returns a slice of n random unique CIDs.
//
// Creates its own random source; safe for concurrent use.
func Cids(n int) []cid.Cid {
	return New().Cids(n)
}

// Identity returns a random unique peer ID, private key, and public key.
//
// Creates its own random source; safe for concurrent use.
func Identity() (peer.ID, crypto.PrivKey, crypto.PubKey) {
	return New().Identity()
}

// Multiaddrs returns a slice of n random unique Multiaddrs with ipv4 addresses.
//
// Creates its own random source; safe for concurrent use.
func Multiaddrs(n int) []multiaddr.Multiaddr {
	return New().Multiaddrs(n)
}

// DnsMultiaddrs returns a slice of n random unique Multiaddrs with dns addresses.
//
// Creates its own random source; safe for concurrent use.
func DnsMultiaddrs(n int) []multiaddr.Multiaddr {
	return New().DnsMultiaddrs(n)
}

// HttpMultiaddrs returns a slice of n random unique Multiaddrs with ipv4
// addresses and http protocol.
//
// Creates its own random source; safe for concurrent use.
func HttpMultiaddrs(n int) []multiaddr.Multiaddr {
	return New().HttpMultiaddrs(n)
}

// HttpDnsMultiaddrs returns a slice of n random unique Multiaddrs with dns
// addresses and http protocol.
//
// Creates its own random source; safe for concurrent use.
func HttpDnsMultiaddrs(n int) []multiaddr.Multiaddr {
	return New().HttpDnsMultiaddrs(n)
}

// Multihashes returns a slice of n random unique Multihashes.
//
// Creates its own random source; safe for concurrent use.
func Multihashes(n int) []multihash.Multihash {
	return New().Multihashes(n)
}

// Name returns a string of n random lower-alphanumeric characters.
//
// Creates its own random source; safe for concurrent use.
func Name(size int) string {
	return New().Name(size)
}

// NameSize returns a string of random lower-alphanumeric characters, having a
// random size of at least minSize and at most maxSize.
//
// Creates its own random source; safe for concurrent use.
func NameSize(minSize, maxSize int) string {
	return New().NameSize(minSize, maxSize)
}

// Peers returns a slice of n random peer IDs.
//
// Creates its own random source; safe for concurrent use.
func Peers(n int) []peer.ID {
	return New().Peers(n)
}

// AddrInfos returns a slice AddrInfo with numPeers elements. Each AddrInfo has
// a unique ID and numAddrs Addresses. The multiaddrs are ipv4 addresses.
//
// Creates its own random source; safe for concurrent use.
func AddrInfos(numPeers, numAddrs int) []peer.AddrInfo {
	return New().AddrInfos(numPeers, numAddrs)
}

// DnsAddrInfos returns a slice AddrInfo with numPeers elements. Each AddrInfo
// has a unique ID and numAddrs Addresses. The multiaddrs are dns addresses.
//
// Creates its own random source; safe for concurrent use.
func DnsAddrInfos(numPeers, numAddrs int) []peer.AddrInfo {
	return New().DnsAddrInfos(numPeers, numAddrs)
}

// HttpAddrInfos returns a slice AddrInfo with numPeers elements. Each AddrInfo
// has a unique ID and numAddrs Addresses. The multiaddrs are ipv4 addresses
// with http protocol
//
// Creates its own random source; safe for concurrent use.
func HttpAddrInfos(numPeers, numAddrs int) []peer.AddrInfo {
	return New().HttpAddrInfos(numPeers, numAddrs)
}

// HttpDnsAddrInfos returns a slice AddrInfo with numPeers elements. Each
// AddrInfo has a unique ID and numAddrs Addresses. The multiaddrs are dns
// addresses with http protocol.
//
// Creates its own random source; safe for concurrent use.
func HttpDnsAddrInfos(numPeers, numAddrs int) []peer.AddrInfo {
	return New().HttpDnsAddrInfos(numPeers, numAddrs)
}

func addrsToMultiaddrs(addrs []string) []multiaddr.Multiaddr {
	maddrs := make([]multiaddr.Multiaddr, len(addrs))
	for i, addr := range addrs {
		maddr, err := multiaddr.NewMultiaddr(addr)
		if err != nil {
			panic(err)
		}
		maddrs[i] = maddr
	}
	return maddrs
}

func addrsToHttpMultiaddrs(addrs []string) []multiaddr.Multiaddr {
	httpMultiaddrComponent := multiaddr.StringCast("/http")
	maddrs := make([]multiaddr.Multiaddr, len(addrs))
	for i, addr := range addrs {
		maddr, err := multiaddr.NewMultiaddr(addr)
		if err != nil {
			panic(err)
		}
		maddrs[i] = multiaddr.Join(maddr, httpMultiaddrComponent)
	}
	return maddrs
}
