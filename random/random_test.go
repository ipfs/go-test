package random_test

import (
	"strings"
	"sync"
	"testing"

	blocks "github.com/ipfs/go-block-format"
	"github.com/ipfs/go-test/random"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/multiformats/go-multiaddr"
	"github.com/multiformats/go-multihash"
	"github.com/stretchr/testify/require"
)

func TestAddrs(t *testing.T) {
	addrs := random.Addrs(3)
	require.Len(t, addrs, 3)
	for _, a := range addrs {
		require.True(t, strings.HasPrefix(a, "/ip4/"))
		require.Equal(t, 3, strings.Count(a, "."))
		require.Contains(t, a, "/tcp/")
		_, err := multiaddr.NewMultiaddr(a)
		require.NoError(t, err)
	}
}

func TestBytes(t *testing.T) {
	b1 := random.Bytes(32)
	b2 := random.Bytes(32)
	require.Len(t, b1, 32)
	require.NotEqual(t, b1, b2)
	t.Logf("bytes: %x", b1)
	t.Logf("bytes: %x", b2)
}

func TestBlocksOfSize(t *testing.T) {
	const blockSize = 64
	blks := random.BlocksOfSize(3, blockSize)
	require.Len(t, blks, 3)
	for _, b := range blks {
		require.Equal(t, blockSize, len(b.RawData()))
		require.Equal(t, blocks.NewBlock(b.RawData()).Cid(), b.Cid(), "block CIDs mismatch")
	}
}

func TestDnsAddrs(t *testing.T) {
	addrs := random.DnsAddrs(3)
	require.Len(t, addrs, 3)
	for _, a := range addrs {
		require.True(t, strings.HasPrefix(a, "/dns4/"))
		require.Equal(t, 2, strings.Count(a, "."))
		require.Contains(t, a, ".example.com/tcp/")
		_, err := multiaddr.NewMultiaddr(a)
		require.NoError(t, err)
	}
}

func TestMultiaddrs(t *testing.T) {
	const n = 2000
	ms := random.Multiaddrs(n)
	require.Len(t, ms, n)
	for _, ma := range ms {
		maStr := ma.String()
		after, ok := strings.CutPrefix(maStr, "/ip4/")
		require.True(t, ok, "missing /ip4/ prefix")
		require.False(t, strings.HasPrefix(after, "0."), "bad addr:", maStr)
		require.False(t, strings.HasPrefix(after, "255."), "bad addr:", maStr)
	}
}

func TestDnsMultiaddrs(t *testing.T) {
	ms := random.DnsMultiaddrs(3)
	require.Len(t, ms, 3)
	for _, ma := range ms {
		maStr := ma.String()
		require.True(t, strings.HasPrefix(maStr, "/dns4/"))
		t.Log("dns multiaddr:", maStr)
	}
}

func TestHttpMultiaddrs(t *testing.T) {
	hms := random.HttpMultiaddrs(3)
	require.Len(t, hms, 3)
	for _, ma := range hms {
		maStr := ma.String()
		require.True(t, strings.HasPrefix(maStr, "/ip4/"))
		require.True(t, strings.HasSuffix(maStr, "/http"))
		t.Log("http multiaddr:", maStr)
	}
}

func TestHttpDnsMultiaddrs(t *testing.T) {
	hdms := random.HttpDnsMultiaddrs(3)
	require.Len(t, hdms, 3)
	for _, ma := range hdms {
		maStr := ma.String()
		require.True(t, strings.HasPrefix(maStr, "/dns4/"))
		require.True(t, strings.HasSuffix(maStr, "/http"))
		t.Log("http multiaddr:", maStr)
	}
}

func TestAddrInfos(t *testing.T) {
	const (
		numPeers = 3
		numAddrs = 2
	)
	addrInfos := random.AddrInfos(numPeers, numAddrs)
	require.Len(t, addrInfos, numPeers)
	for _, addrInfo := range addrInfos {
		require.Len(t, addrInfo.Addrs, numAddrs)
		for _, addr := range addrInfo.Addrs {
			maStr := addr.String()
			require.True(t, strings.HasPrefix(maStr, "/ip4/"))
			require.False(t, strings.HasSuffix(maStr, "/http"))
		}
		t.Log("AddrInfo:", addrInfo)
	}
}

func TestDnsAddrInfos(t *testing.T) {
	const (
		numPeers = 3
		numAddrs = 2
	)
	addrInfos := random.DnsAddrInfos(numPeers, numAddrs)
	require.Len(t, addrInfos, numPeers)
	for _, addrInfo := range addrInfos {
		require.Len(t, addrInfo.Addrs, numAddrs)
		for _, addr := range addrInfo.Addrs {
			maStr := addr.String()
			require.True(t, strings.HasPrefix(maStr, "/dns4/"))
			require.False(t, strings.HasSuffix(maStr, "/http"))
		}
		t.Log("AddrInfo:", addrInfo)
	}
}

func TestHttpAddrInfos(t *testing.T) {
	const (
		numPeers = 3
		numAddrs = 2
	)
	addrInfos := random.HttpAddrInfos(numPeers, numAddrs)
	require.Len(t, addrInfos, numPeers)
	for _, addrInfo := range addrInfos {
		require.Len(t, addrInfo.Addrs, numAddrs)
		for _, addr := range addrInfo.Addrs {
			maStr := addr.String()
			require.True(t, strings.HasPrefix(maStr, "/ip4/"))
			require.True(t, strings.HasSuffix(maStr, "/http"))
		}
		t.Log("AddrInfo:", addrInfo)
	}
}
func TestHttpDnsAddrInfos(t *testing.T) {
	const (
		numPeers = 3
		numAddrs = 2
	)
	addrInfos := random.HttpDnsAddrInfos(numPeers, numAddrs)
	require.Len(t, addrInfos, numPeers)
	for _, addrInfo := range addrInfos {
		require.Len(t, addrInfo.Addrs, numAddrs)
		for _, addr := range addrInfo.Addrs {
			maStr := addr.String()
			require.True(t, strings.HasPrefix(maStr, "/dns4/"))
			require.True(t, strings.HasSuffix(maStr, "/http"))
		}
		t.Log("AddrInfo:", addrInfo)
	}
}

func TestCids(t *testing.T) {
	cids := random.Cids(3)
	require.Len(t, cids, 3)
	for _, c := range cids {
		require.True(t, strings.HasPrefix(c.String(), "baguqeera"))
		t.Log("cid:", c.String())
	}
}

func TestIdentity(t *testing.T) {
	id, pvtKey, pubKey := random.Identity()

	testID, err := peer.IDFromPrivateKey(pvtKey)
	require.NoError(t, err)
	require.Equal(t, id, testID)
	testPub := pvtKey.GetPublic()
	require.Equal(t, pubKey, testPub)
}

func TestMultihashes(t *testing.T) {
	mhs := random.Multihashes(3)
	require.Len(t, mhs, 3)
	for _, mh := range mhs {
		decMh, err := multihash.Decode(mh)
		require.NoError(t, err)
		require.Equal(t, int(decMh.Code), multihash.SHA2_256)
	}
}

func TestName(t *testing.T) {
	const nameLen = 8
	var prevName string
	for range 3 {
		name := random.Name(nameLen)
		require.Len(t, name, nameLen)
		if prevName != "" {
			require.NotEqual(t, prevName, name)
		}
		prevName = name
	}
}

func TestNameSize(t *testing.T) {
	const (
		minSize  = 4
		maxSize  = 16
		maxIters = (maxSize - minSize) * 1000
	)
	wantSizes := make(map[int]struct{}, maxSize-minSize)
	for i := minSize; i <= maxSize; i++ {
		wantSizes[i] = struct{}{}
	}
	var prevName string
	var iters int
	for len(wantSizes) != 0 {
		name := random.NameSize(minSize, maxSize)
		require.GreaterOrEqual(t, len(name), minSize)
		require.LessOrEqual(t, len(name), maxSize)
		delete(wantSizes, len(name))
		if prevName != "" {
			require.NotEqual(t, prevName, name)
		}
		prevName = name
		if iters == maxIters {
			t.Fatalf("did not generate all name sizes within %d tries", maxIters)
		}
		iters++
	}
	t.Log("got all sizes in", iters, "iterarions")
}

func TestPeers(t *testing.T) {
	peerIDs := random.Peers(3)
	require.Len(t, peerIDs, 3)
	for _, peerID := range peerIDs {
		peerStr := peerID.String()
		require.True(t, strings.HasPrefix(peerStr, "12D3Koo"))
		t.Log("peerID:", peerStr)
	}
}

// TestSeed tests that setting seed back to its initial value generates the
// same results.
func TestSeed(t *testing.T) {
	initSeed := random.Seed()

	random.SetSeed(initSeed)
	b1 := random.Bytes(32)
	firstNum := random.SequenceNext()

	random.SetSeed(initSeed)
	b2 := random.Bytes(32)
	secondNum := random.SequenceNext()

	require.Equal(t, b1, b2)
	require.Equal(t, firstNum, secondNum)
}

func TestSequence(t *testing.T) {
	const (
		seqCount = 5
		seqSize  = 10
	)
	firstNum := random.SequenceNext()
	secondNum := random.Sequence(1)[0]
	require.Equal(t, firstNum+1, secondNum)

	seen := make(map[uint64]struct{}, seqSize*seqCount+1)
	seen[firstNum] = struct{}{}
	seen[secondNum] = struct{}{}

	seqs := make(chan []uint64)
	startGate := make(chan struct{})
	var ready sync.WaitGroup
	ready.Add(seqCount)

	for range seqCount {
		go func() {
			ready.Done()
			<-startGate
			seq := random.Sequence(seqSize)
			seqs <- seq
		}()
	}

	ready.Wait()
	close(startGate)

	for range seqCount {
		seq := <-seqs
		for _, num := range seq {
			_, found := seen[num]
			require.Falsef(t, found, "sequence number %d is not unique", num)
			seen[num] = struct{}{}
		}
	}
	lastNum := random.SequenceNext()
	t.Log("first seq num:", firstNum)
	t.Log("last seq num: ", lastNum)
	require.Equal(t, secondNum+(seqCount*seqSize)+1, lastNum, "expected lastnum to be %d + %d + 1, was %d", secondNum, seqCount*seqSize, lastNum)
}

func TestNewRand(t *testing.T) {
	rng1 := random.NewSeededRand(137)
	rng2 := random.NewSeededRand(137)
	allEqual := true
	for range 100 {
		n1 := rng1.Int()
		n2 := rng2.Int()
		if n1 != n2 {
			allEqual = false
			break
		}
	}
	require.True(t, allEqual)

	rng1 = random.NewRand()
	rng2 = random.NewRand()
	for range 100 {
		n1 := rng1.Int()
		n2 := rng2.Int()
		if n1 != n2 {
			allEqual = false
			break
		}
	}
	require.False(t, allEqual)
}

func TestRead(t *testing.T) {
	buf1 := make([]byte, 16)
	buf2 := make([]byte, 16)

	random.NewRand().Read(buf1)
	random.NewRand().Read(buf2)
	require.NotEqual(t, buf1, buf2)
}
