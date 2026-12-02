#ifndef PRIMITIVES_HPP
#define PRIMITIVES_HPP

#include <atomic>
#include <condition_variable>
#include <cstddef>
#include <mutex>

// 1. SpinLock: активное ожидание на атомарном флаге
class SpinLock {
private:
    std::atomic_flag flag = ATOMIC_FLAG_INIT;

public:
    void lock() noexcept;
    void unlock() noexcept;
};

// 2. SpinWaitLock: гибридное ожидание (короткий спин + yield)
class SpinWaitLock {
private:
    std::atomic_flag flag = ATOMIC_FLAG_INIT;
    static constexpr int SPIN_LIMIT = 100;

public:
    void lock() noexcept;
    void unlock() noexcept;
};

// 3. Monitor: мьютекс + условная переменная
class Monitor {
private:
    std::mutex mtx;
    std::condition_variable cv;
    bool locked = false;

public:
    void enter();
    void exit();
};

// 4. Semaphore: счетчик разрешений
class Semaphore {
private:
    std::mutex mtx;
    std::condition_variable cv;
    int count;

public:
    explicit Semaphore(int initialCount = 1);
    void acquire();
    void release();
};

// 5. Barrier: многоразовый барьер синхронизации фаз
class Barrier {
private:
    std::mutex mtx;
    std::condition_variable cv;
    int threshold;
    int count;
    std::size_t generation = 0;

public:
    explicit Barrier(int numThreads);
    void arrive_and_wait();
};

#endif