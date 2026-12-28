# Which grant wins?

Java 17–21 · [Decision logic](Access.java) · [Executable checks](Demo.java)

Alice checks an unrelated repository first. On her repository a 60-second grant overlaps a deny that expires after ten seconds.

From this directory run `sh run.sh` with JDK 17 or 21. The program checks **At start** and **At second 10** and prints both traces. A failed invariant exits with a nonzero status.

This standalone port isolates the core decision using in-memory state. The original interface and storage remain in the parent project. The [Spring Boot lab](https://wbdevkz.github.io/java-backend-lab/#Access) presents the same cases. Synthetic examples developed with Codex.
