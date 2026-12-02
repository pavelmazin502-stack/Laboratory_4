#pragma once

#include <cstddef>
#include <string>
#include <vector>

struct ExamResult {
    int semester;
    std::string subject;
    int grade; // от 2 до 5
};

struct Student {
    std::string fullName;
    std::string group;
    std::vector<ExamResult> sessionResults;
};

// Проверка: учится ли студент в группе targetGroup и сдал ли все экзамены за targetSemester на 4 и 5
bool receivesScholarship(const Student& student, const std::string& targetGroup, int targetSemester);

// Генерация тестового набора данных
std::vector<Student> generateStudents(std::size_t count);

// Однопоточная обработка
std::vector<Student> filterSingleThreaded(
    const std::vector<Student>& students,
    const std::string& targetGroup,
    int targetSemester
);

// Многопоточная обработка
std::vector<Student> filterMultiThreaded(
    const std::vector<Student>& students,
    const std::string& targetGroup,
    int targetSemester,
    std::size_t numThreads
);