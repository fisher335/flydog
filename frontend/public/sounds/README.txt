Drop your own audio files here to override the built-in synthesized sounds.
Files placed here are served at /sounds/<name> and are embedded into the app on
the next build.

Filenames (mp3, wav, or ogg all work if the browser supports them; use exactly
these names, or edit the names in src/App.tsx):

  online.mp3  - played when the LAN engine starts (online cue)
  msg.mp3     - played when a new message arrives
  click.mp3   - played when clicking buttons / contacts

If a file is missing, the app falls back to a synthesized sound, so it is safe
to leave this folder empty.

Only use audio you have the rights to use.
