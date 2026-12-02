#include "primitives.hpp"
#include <thread>

#if defined(__x86_64__) || defined(_M_X64)
#include <immintrin.h>
#define CPU_PAUSE() _mm_pause()
#elif defined(__aarch64__)
#define CPU_PAUSE() asm volatile("yield" ::: "memory")
#else
#define CPU_PAUSE() std::this_thread::yield()
#endif

void SpinLock::lock() noexcept {
    while (flag.test_and_set(std::memory_order_acquire)) {
        // Активный цикл ожидания
    }
}

void SpinLock::unlock() noexcept {
    flag.clear(std::memory_order_release);
}

void SpinWaitLock::lock() noexcept {
    int spins = 0;
    while (flag.test_and_set(std::memory_order_acquire)) {
        if (spins < SPIN_LIMIT) {
            CPU_PAUSE();
            ++spins;
        } else {
            std::this_thread::yield();
        }
    }
}

void SpinWaitLock::unlock() noexcept {
    flag.clear(std::memory_order_release);
}

void Monitor::enter() {
    std::unique_lock<std::mutex> lk(mtx);
    cv.wait(lk, [this] { return !locked; });
    locked = true;
}

void Monitor::exit() {
    {
        std::lock_guard<std::mutex> lk(mtx);
        locked = false;
    }
    cv.notify_one();
}

Semaphore::Semaphore(int initialCount) : count(initialCount) {}

void Semaphore::acquire() {
    std::unique_lock<std::mutex> lk(mtx);
    cv.wait(lk, [this] { return count > 0; });
    --count;
}

void Semaphore::release() {
    {
        std::lock_guard<std::mutex> lk(mtx);
        ++count;
    }
    cv.notify_one();
}

Barrier::Barrier(int numThreads) : threshold(numThreads), count(numThreads) {}

void Barrier::arrive_and_wait() {
    std::unique_lock<std::mutex> lk(mtx);
    std::size_t gen = generation;
    if (--count == 0) {
        ++generation;
        count = threshold;
        cv.notify_all();
    } else {
        cv.wait(lk, [this, gen] { return gen != generation; });
    }
}