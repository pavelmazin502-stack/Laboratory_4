#include "task3.hpp"

#include <algorithm>
#include <array>
#include <chrono>
#include <iostream>
#include <mutex>
#include <random>
#include <string>
#include <thread>
#include <vector>

namespace {

constexpr int NUM_PHILOSOPHERS = 5;
constexpr int MEALS_PER_PHILOSOPHER = 3;

class DiningTable {
private:
    std::array<std::mutex, NUM_PHILOSOPHERS> forks;
    std::mutex printMutex;

    void logAction(int id, const std::string& action) {
        std::lock_guard<std::mutex> lock(printMutex);
        std::cout << "[Философ " << id << "] " << action << "\n";
    }

public:
    void philosopherRoutine(int id) {
        std::mt19937 gen(1000 + id);
        std::uniform_int_distribution<int> delayDist(80, 200);

        int leftFork = id;
        int rightFork = (id + 1) % NUM_PHILOSOPHERS;

        // Иерархия ресурсов: сначала берем вилку с меньшим номером, затем с большим
        int firstFork = std::min(leftFork, rightFork);
        int secondFork = std::max(leftFork, rightFork);

        for (int meal = 1; meal <= MEALS_PER_PHILOSOPHER; ++meal) {
            logAction(id, "размышляет...");
            std::this_thread::sleep_for(std::chrono::milliseconds(delayDist(gen)));

            logAction(id, "проголодался и тянется за вилками " + std::to_string(firstFork) + " и " + std::to_string(secondFork));
            std::unique_lock<std::mutex> lockFirst(forks[firstFork]);
            std::unique_lock<std::mutex> lockSecond(forks[secondFork]);

            logAction(
                id,
                "взял обе вилки (" + std::to_string(firstFork) + ", " + std::to_string(secondFork) +
                ") и ест (" + std::to_string(meal) + "/" + std::to_string(MEALS_PER_PHILOSOPHER) + ")"
            );
            std::this_thread::sleep_for(std::chrono::milliseconds(delayDist(gen)));

            logAction(id, "положил вилки " + std::to_string(firstFork) + " и " + std::to_string(secondFork));
        }

        logAction(id, "завершил трапезу и покинул стол.");
    }
};

} // namespace

void runTask3() {
    std::cout << "\n--- Задание 3 (Вариант 2): Обедающие философы ---\n";
    std::cout << "Запуск модели (" << NUM_PHILOSOPHERS << " философов, защита от deadlock: иерархия ресурсов)\n\n";

    DiningTable table;
    std::vector<std::thread> philosophers;
    philosophers.reserve(NUM_PHILOSOPHERS);

    for (int i = 0; i < NUM_PHILOSOPHERS; ++i) {
        philosophers.emplace_back(&DiningTable::philosopherRoutine, &table, i);
    }

    for (auto& ph : philosophers) {
        ph.join();
    }

    std::cout << "\nВсе философы успешно пообедали без взаимных блокировок.\n";
}