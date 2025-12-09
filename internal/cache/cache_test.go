package cache

import (
	"testing"
	"time"

	"github.com/miekg/dns"
)

func TestCacheSetGet(t *testing.T) {
	c := New(100, true)

	// Create a test question
	q := dns.Question{
		Name:   "example.com.",
		Qtype:  dns.TypeA,
		Qclass: dns.ClassINET,
	}

	// Create a test message
	msg := new(dns.Msg)
	msg.SetQuestion(q.Name, q.Qtype)
	msg.Answer = append(msg.Answer, &dns.A{
		Hdr: dns.RR_Header{
			Name:   q.Name,
			Rrtype: dns.TypeA,
			Class:  dns.ClassINET,
			Ttl:    300,
		},
		A: []byte{1, 2, 3, 4},
	})

	// Set in cache
	c.Set(q, msg, 5*time.Minute)

	// Get from cache
	cached := c.Get(q)
	if cached == nil {
		t.Fatal("expected cached response, got nil")
	}

	if len(cached.Answer) != 1 {
		t.Fatalf("expected 1 answer, got %d", len(cached.Answer))
	}
}

func TestCacheMiss(t *testing.T) {
	c := New(100, true)

	q := dns.Question{
		Name:   "notcached.com.",
		Qtype:  dns.TypeA,
		Qclass: dns.ClassINET,
	}

	cached := c.Get(q)
	if cached != nil {
		t.Fatal("expected nil for cache miss")
	}
}

func TestCacheDisabled(t *testing.T) {
	c := New(100, false) // disabled

	q := dns.Question{
		Name:   "example.com.",
		Qtype:  dns.TypeA,
		Qclass: dns.ClassINET,
	}

	msg := new(dns.Msg)
	msg.SetQuestion(q.Name, q.Qtype)
	msg.Answer = append(msg.Answer, &dns.A{
		Hdr: dns.RR_Header{
			Name:   q.Name,
			Rrtype: dns.TypeA,
			Class:  dns.ClassINET,
			Ttl:    300,
		},
		A: []byte{1, 2, 3, 4},
	})

	c.Set(q, msg, 5*time.Minute)

	// Should return nil when disabled
	cached := c.Get(q)
	if cached != nil {
		t.Fatal("expected nil when cache is disabled")
	}
}

func TestCacheLRUEviction(t *testing.T) {
	c := New(2, true) // max 2 entries

	// Add 3 entries
	for i := 0; i < 3; i++ {
		q := dns.Question{
			Name:   dns.Fqdn("example" + string(rune('0'+i)) + ".com"),
			Qtype:  dns.TypeA,
			Qclass: dns.ClassINET,
		}
		msg := new(dns.Msg)
		msg.SetQuestion(q.Name, q.Qtype)
		msg.Answer = append(msg.Answer, &dns.A{
			Hdr: dns.RR_Header{Name: q.Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 300},
			A:   []byte{1, 2, 3, 4},
		})
		c.Set(q, msg, 5*time.Minute)
	}

	// Should have only 2 entries (LRU eviction)
	if c.Len() != 2 {
		t.Fatalf("expected 2 entries after eviction, got %d", c.Len())
	}
}

func TestCacheKey(t *testing.T) {
	q := dns.Question{
		Name:   "example.com.",
		Qtype:  dns.TypeA,
		Qclass: dns.ClassINET,
	}

	key := Key(q)
	expected := "example.com.:A:IN"
	if key != expected {
		t.Fatalf("expected key %q, got %q", expected, key)
	}
}
