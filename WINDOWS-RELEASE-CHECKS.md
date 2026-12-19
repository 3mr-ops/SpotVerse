# SpotVerse Windows release checks

Run `powershell -NoProfile -File .\scripts\Test-SpotVerseSmoke.ps1` from a clean Windows checkout with the project's Go toolchain. The smoke script uses a disposable profile, refuses to pass if any named test is missing, and fails when a test fails. It does not open the installed app or sign into Spotify.

Before shipping a candidate, run the smoke suite plus the existing full test workflow. Then launch the actual Windows candidate with a test profile and check:
1. Start a playlist, see its button switch to Pause, pause it, and resume the same playlist.
2. Scroll Home both ways, open the last shelf card, and repeat with Arabic active.
3. Search, clear the box, press Down, and select a recent search. Confirm Listening Stats cards show plays and minutes in both languages.
4. Open lyrics, close all lyrics surfaces, and confirm translation stops. Relaunch the candidate and check the chosen language persists.
5. Note the candidate build and record each check as pass, fail, or not run. Do not treat a network or account blocker as a pass.

The automated tests do not verify live Spotify playback or subjective scrolling smoothness. Keep experimental builds separate from releases.
