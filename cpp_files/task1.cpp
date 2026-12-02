#include "task1.hpp"
#include "primitives.hpp"

#include <barrier>
#include <chrono>
#include <iomanip>
#include <iostream>
#include <mutex>
#include <random>
#include <semaphore>
#include <string>
#include <thread>
#include <vector>

namespace {

char randomAscii(std::mt19937& gen) {
    std::uniform_int_distribution<int> dist(33, 126);
    return static_cast<char>(dist(gen));
}

template <typename LockFunc, typename UnlockFunc>
double benchmarkPrimitive(int numThreads, int opsPerThread, LockFunc lockFn, UnlockFunc unlockFn, int runs = 5) {
    // Прогрев (Warm-up)
    {
        std::string warmupBuf;
        warmupBuf.reserve(static_cast<size_t>(numThreads) * 100);
        std::vector<std::thread> threads;
        for (int t = 0; t < numThreads; ++t) {
            threads.emplace_back([&, t]() {
                std::mt19937 gen(100 + t);
                for (int i = 0; i < 100; ++i) {
                    char c = randomAscii(gen);
                    lockFn();
                    warmupBuf.push_back(c);
                    unlockFn();
                }
            });
        }
        for (auto& th : threads) th.join();
    }

    double totalMs = 0.0;
    for (int r = 0; r < runs; ++r) {
        std::string sharedBuffer;
        sharedBuffer.reserve(static_cast<size_t>(numThreads) * opsPerThread);

        auto start = std::chrono::high_resolution_clock::now();
        std::vector<std::thread> threads;
        threads.reserve(numThreads);

        for (int t = 0; t < numThreads; ++t) {
            threads.emplace_back([&, t]() {
                std::mt19937 gen(42 + t + r);
                for (int i = 0; i < opsPerThread; ++i) {
                    char c = randomAscii(gen);
                    lockFn();
                    sharedBuffer.push_back(c);
                    unlockFn();
                }
            });
        }
        for (auto& th : threads) th.join();
        auto end = std::chrono::high_resolution_clock::now();

        if (sharedBuffer.size() != static_cast<size_t>(numThreads) * opsPerThread) {
            std::cerr << "Ошибка целостности буфера!\n";
        }
        totalMs += std::chrono::duration<double, std::milli>(end - start).count();
    }
    return totalMs / runs;
}

double benchmarkBarrier(int numThreads, int opsPerThread, int runs = 5) {
    double totalMs = 0.0;
    for (int r = 0; r < runs; ++r) {
        std::string sharedBuffer(static_cast<size_t>(numThreads) * opsPerThread, ' ');
        Barrier syncPoint(numThreads);

        auto start = std::chrono::high_resolution_clock::now();
        std::vector<std::thread> threads;
        threads.reserve(numThreads);

        for (int t = 0; t < numThreads; ++t) {
            threads.emplace_back([&, t]() {
                std::mt19937 gen(42 + t + r);
                for (int step = 0; step < opsPerThread; ++step) {
                    char c = randomAscii(gen);
                    sharedBuffer[static_cast<size_t>(step) * numThreads + t] = c;
                    syncPoint.arrive_and_wait();
                }
            });
        }
        for (auto& th : threads) th.join();
        auto end = std::chrono::high_resolution_clock::now();

        totalMs += std::chrono::duration<double, std::milli>(end - start).count();
    }
    return totalMs / runs;
}

} // namespace

void runTask1() {
    int numThreads = 4;
    int opsPerThread = 50000;

    std::cout << "\n--- Задание 1: Сравнение примитивов синхронизации ---\n";
    std::cout << "Введите количество потоков (по умолчанию 4): ";
    if (!(std::cin >> numThreads) || numThreads <= 0) numThreads = 4;

    std::cout << "Введите количество символов на поток (по умолчанию 50000): ";
    if (!(std::cin >> opsPerThread) || opsPerThread <= 0) opsPerThread = 50000;

    std::mutex mtx;
    Semaphore sem(1);
    SpinLock spin;
    SpinWaitLock spinWait;
    Monitor monitor;

    double tMutex    = benchmarkPrimitive(numThreads, opsPerThread, [&] { mtx.lock(); }, [&] { mtx.unlock(); });
    double tSem      = benchmarkPrimitive(numThreads, opsPerThread, [&] { sem.acquire(); }, [&] { sem.release(); });
    double tSpin     = benchmarkPrimitive(numThreads, opsPerThread, [&] { spin.lock(); }, [&] { spin.unlock(); });
    double tSpinWait = benchmarkPrimitive(numThreads, opsPerThread, [&] { spinWait.lock(); }, [&] { spinWait.unlock(); });
    double tMonitor  = benchmarkPrimitive(numThreads, opsPerThread, [&] { monitor.enter(); }, [&] { monitor.exit(); });
    double tBarrier  = benchmarkBarrier(numThreads, opsPerThread);

    std::cout << "\nПотоков: " << numThreads << ", операций на поток: " << opsPerThread << "\n\n";
    std::cout << std::left << std::setw(15) << "Примитив" << std::setw(20) << "Среднее время (мс)" << "Особенности работы\n";
    std::cout << std::string(80, '-') << "\n";
    std::cout << std::left << std::setw(15) << "SpinLock"  << std::setw(20) << std::fixed << std::setprecision(3) << tSpin     << "Быстрый на коротких секциях, нагружает CPU на 100%\n";
    std::cout << std::left << std::setw(15) << "SpinWait"  << std::setw(20) << tSpinWait << "Баланс между спином и yield(), снижает холостую нагрузку\n";
    std::cout << std::left << std::setw(15) << "Mutex"     << std::setw(20) << tMutex    << "Оптимален для общих критических секций, усыпляет поток в ОС\n";
    std::cout << std::left << std::setw(15) << "Semaphore" << std::setw(20) << tSem      << "Близок к Mutex, но не привязан к потоку-владельцу\n";
    std::cout << std::left << std::setw(15) << "Monitor"   << std::setw(20) << tMonitor  << "Накладные расходы на condition_variable при входе/выходе\n";
    std::cout << std::left << std::setw(15) << "Barrier"   << std::setw(20) << tBarrier  << "Синхронизирует фазы всех потоков на каждом шаге\n";
}