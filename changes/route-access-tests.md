---
section: Testing and CI
---
- **Every API route is tested against every role.** The tests also check that no tenant can reach another and that retired tenants refuse writes. A new route fails them until someone decides which roles may call it.
