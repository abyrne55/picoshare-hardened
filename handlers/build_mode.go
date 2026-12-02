package handlers

// Clients may cache embedded assets, but the lifetime is bounded so that
// clients eventually recover if a deployment reuses a process or URL.
const staticCacheControl = "public, max-age=3600"
