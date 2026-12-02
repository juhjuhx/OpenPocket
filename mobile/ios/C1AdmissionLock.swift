import Foundation

// Cross-process mutual exclusion for the one-time admission receipt.
// Data.write(.atomic) serializes only within one process; it cannot guarantee
// a check-and-reserve across two CLI processes. A kernel-enforced flock on a
// lock file in the data directory gives non-blocking exclusive ownership so at
// most one process ever obtains admission for a product path.
//
// The lock file is intentionally left on disk after unlock: flock ownership is
// tied to the file descriptor (released on close / process exit), so a stale
// lock file is simply re-acquirable by the next process. No dependent package
// is added; only the system Darwin/Glibc flock interface is used.

#if canImport(Darwin)
import Darwin
#elseif canImport(Glibc)
import Glibc
#else
#error("AdmissionLock requires a platform providing flock(2)")
#endif

/// Non-blocking exclusive admission lock. `tryLock()` returns true only when
/// this process obtains ownership; every other caller is immediately refused.
final class C1AdmissionLock {
    private let lockURL: URL
    private var lockFd: Int32 = -1

    init(directory: URL) {
        self.lockURL = directory.appendingPathComponent("admission.lock")
    }

    /// Attempt to acquire exclusive ownership. Non-blocking: returns false at
    /// once if another process already holds the lock.
    func tryLock() -> Bool {
        do {
            try FileManager.default.createDirectory(
                at: lockURL.deletingLastPathComponent(),
                withIntermediateDirectories: true
            )
        } catch {
            return false
        }
        let fd = open(lockURL.path, O_CREAT | O_RDWR, 0o600)
        guard fd >= 0 else { return false }
#if canImport(Darwin)
        let rc = flock(fd, LOCK_EX | LOCK_NB)
#else
        let rc = flock(fd, LOCK_EX | LOCK_NB)
#endif
        if rc != 0 {
            close(fd)
            return false
        }
        lockFd = fd
        return true
    }

    /// Release ownership. The lock file remains on disk (harmless) so a later
    /// process can re-acquire it.
    func unlock() {
        if lockFd >= 0 {
            close(lockFd)
            lockFd = -1
        }
    }

    deinit {
        unlock()
    }
}
