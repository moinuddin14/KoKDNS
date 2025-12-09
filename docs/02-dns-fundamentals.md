# DNS Fundamentals

---

## What is DNS?

**Domain Name System** — The internet's phone book

```
google.com  →  142.251.43.142
```

Translates human-readable names to IP addresses.

---

## DNS Query Flow

```
┌──────────┐     ┌──────────────┐     ┌──────────────┐
│  Client  │────▶│ DNS Resolver │────▶│ Authoritative│
│ (Browser)│◀────│   (KoKDNS)   │◀────│    Server    │
└──────────┘     └──────────────┘     └──────────────┘
     1. Query         2. Forward          3. Lookup
     6. Response      5. Cache            4. Answer
```

---

## DNS Record Types

| Type | Purpose | Example |
|------|---------|---------|
| **A** | IPv4 address | `93.184.216.34` |
| **AAAA** | IPv6 address | `2606:2800:220:1::` |
| **CNAME** | Alias | `www` → `example.com` |
| **MX** | Mail server | `mail.google.com` |
| **TXT** | Text data | SPF, DKIM records |
| **NS** | Nameserver | `ns1.example.com` |

---

## DNS Message Structure

```
┌─────────────────────────────────────┐
│            Header (12 bytes)        │
├─────────────────────────────────────┤
│            Question Section         │
├─────────────────────────────────────┤
│            Answer Section           │
├─────────────────────────────────────┤
│           Authority Section         │
├─────────────────────────────────────┤
│          Additional Section         │
└─────────────────────────────────────┘
```

---

## Types of DNS Servers

| Type | Description |
|------|-------------|
| **Authoritative** | Owns the zone data |
| **Recursive** | Full resolution from root |
| **Forwarding** | Forwards to upstream ← *KoKDNS* |
| **Caching** | Stores responses temporarily |

---

## Why Forwarding Resolver?

✅ Simple to implement  
✅ Adds local caching layer  
✅ Enables custom policies  
✅ Works behind corporate firewalls  
✅ Perfect for local development  
