#include "task1.hpp"
#include "task2.hpp"
#include "task3.hpp"

#include <iostream>
#include <limits>

int main() {
    while (true) {
        std::cout << "\n=================================================\n";
        std::cout << "Лабораторная работа №4: Многопоточность\n";
        std::cout << "  1. Задание 1: Сравнение примитивов синхронизации\n";
        std::cout << "  2. Задание 2 (Вариант 14): Студенты со стипендией\n";
        std::cout << "  3. Задание 3 (Вариант 2): Обедающие философы\n";
        std::cout << "  0. Выход\n";
        std::cout << "Выберите пункт меню: ";

        int choice = -1;
        if (!(std::cin >> choice)) {
            std::cin.clear();
            std::cin.ignore(std::numeric_limits<std::streamsize>::max(), '\n');
            std::cout << "Некорректный ввод. Введите число от 0 до 3.\n";
            continue;
        }

        switch (choice) {
            case 1: runTask1(); break;
            case 2: runTask2(); break;
            case 3: runTask3(); break;
            case 0: return 0;
            default: std::cout << "Неизвестный пункт меню.\n"; break;
        }
    }
}