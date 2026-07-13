# Taste (Continuously Learned by [CommandCode][cmd])

[cmd]: https://commandcode.ai/

# docker
- Do not use Docker for setup; prefer manual local setup instead. Confidence: 0.75

# golang
- Use Go for building the voicevideo sidecar server instead of Node.js or Python. Confidence: 0.75

# infrastructure
- Use Caddy for HTTPS reverse proxy — single binary, auto Let's Encrypt, minimal config. Confidence: 0.70

# workflow
- Prefer practical, simple solutions over complex over-engineering; avoid building elaborate infrastructure when simpler approaches exist. Confidence: 0.70
- When adding features, preserve existing API routes and behavior — do not break the current system. Confidence: 0.78

# frontend
- Use dark design language: Zinc-950/Slate-950 page background (#09090b/#030712), system-ui/Inter sans-serif font, container surfaces at #090e1a/#111827 with 1px solid #1f2937 borders, 12px border-radius for containers, 6px border-radius for inputs/buttons. Confidence: 0.70

# workflow
- When exploring a project, first read markdown documentation files to gain context before visiting any other files; be token-efficient and avoid unnecessary file reads. Confidence: 0.70

