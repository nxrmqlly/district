---

# design of delta system - brain thoughts 
okay lets start from scratch with delta system.
cached cols, yes. because recomputing transacitions on every read is expensive
but on high load, how should influx of changes be logged:
1. into transacions
2. into cache
3. we need bg worker for this?