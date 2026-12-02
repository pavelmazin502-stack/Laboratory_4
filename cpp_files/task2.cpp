#include "task2.hpp"
#include "student.hpp"

#include <algorithm>
#include <chrono>
#include <iomanip>
#include <iostream>
#include <limits>
#include <string>

void runTask2() {
    std::size_t dataSize = 500000;
    std::size_t numThreads = 4;
    std::string targetGroup = "ИВТ-21";
    int targetSemester = 3;

    std::cout << "\n--- Задание 2 (Вариант 14): Студенты со стипендией ---\n";
    std::cout << "Введите размер массива студентов (например, 500000): ";
    if (!(std::cin >> dataSize) || dataSize == 0) {
        std::cin.clear();
        std::cin.ignore(std::numeric_limits<std::streamsize>::max(), '\n');
        dataSize = 500000;
    }

    std::cout << "Введите количество параллельных потоков (например, 4): ";
    if (!(std::cin >> numThreads) || numThreads == 0) {
        std::cin.clear();
        std::cin.ignore(std::numeric_limits<std::streamsize>::max(), '\n');
        numThreads = 4;
    }

    std::cout << "Введите номер группы (ИВТ-21, ИВТ-22, ПИ-21, КБ-21): ";
    std::cin >> targetGroup;

    std::cout << "Введите номер семестра (1..3): ";
    if (!(std::cin >> targetSemester) || targetSemester <= 0) {
        std::cin.clear();
        std::cin.ignore(std::numeric_limits<std::streamsize>::max(), '\n');
        targetSemester = 3;
    }

    std::cout << "\nГенерация " << dataSize << " записей...\n";
    auto students = generateStudents(dataSize);

    // 1. Замер без многопоточности
    auto t1Start = std::chrono::high_resolution_clock::now();
    auto singleRes = filterSingleThreaded(students, targetGroup, targetSemester);
    auto t1End = std::chrono::high_resolution_clock::now();
    double singleMs = std::chrono::duration<double, std::milli>(t1End - t1Start).count();

    // 2. Замер с многопоточностью
    auto t2Start = std::chrono::high_resolution_clock::now();
    auto multiRes = filterMultiThreaded(students, targetGroup, targetSemester, numThreads);
    auto t2End = std::chrono::high_resolution_clock::now();
    double multiMs = std::chrono::duration<double, std::milli>(t2End - t2Start).count();

    std::cout << "\nРезультаты обработки (группа \"" << targetGroup << "\", семестр " << targetSemester << "):\n";
    std::cout << "Время без многопоточности: " << std::fixed << std::setprecision(3) << singleMs << " мс\n";
    std::cout << "Время с многопоточностью (" << numThreads << " потоков): " << multiMs << " мс\n";
    if (multiMs > 0.0) {
        std::cout << "Коэффициент ускорения: " << std::setprecision(2) << (singleMs / multiMs) << "x\n";
    }

    std::cout << "\nКоличество студентов, получивших стипендию: " << multiRes.size() << "\n";
    std::size_t previewCount = std::min<std::size_t>(15, multiRes.size());
    if (previewCount > 0) {
        std::cout << "Список студентов (первые " << previewCount << " записей):\n";
        for (std::size_t i = 0; i < previewCount; ++i) {
            std::cout << "  " << (i + 1) << ". " << multiRes[i].fullName << " (" << multiRes[i].group << ")\n";
        }
    }
}