#include "student.hpp"

#include <algorithm>
#include <iterator>
#include <random>
#include <thread>

bool receivesScholarship(const Student& student, const std::string& targetGroup, int targetSemester) {
    if (student.group != targetGroup) {
        return false;
    }

    bool hasExamsInSemester = false;
    for (const auto& exam : student.sessionResults) {
        if (exam.semester == targetSemester) {
            hasExamsInSemester = true;
            if (exam.grade < 4) {
                return false;
            }
        }
    }
    return hasExamsInSemester;
}

std::vector<Student> generateStudents(std::size_t count) {
    std::vector<Student> students;
    students.reserve(count);

    const std::vector<std::string> lastNames  = {"Иванов", "Петров", "Сидоров", "Смирнов", "Кузнецов", "Попов", "Соколов", "Лебедев"};
    const std::vector<std::string> firstNames = {"Алексей", "Дмитрий", "Максим", "Анна", "Елена", "Мария", "Ольга", "Сергей"};
    const std::vector<std::string> midNames   = {"Александрович", "Сергеевич", "Иванович", "Дмитриевна", "Андреевна", "Павлович"};
    const std::vector<std::string> groups     = {"ИВТ-21", "ИВТ-22", "ПИ-21", "КБ-21"};
    const std::vector<std::string> subjects   = {"Матанализ", "Физика", "Алгоритмы и СД", "Операционные системы", "Базы данных"};

    std::mt19937 gen(2026);
    std::uniform_int_distribution<std::size_t> lnDist(0, lastNames.size() - 1);
    std::uniform_int_distribution<std::size_t> fnDist(0, firstNames.size() - 1);
    std::uniform_int_distribution<std::size_t> mnDist(0, midNames.size() - 1);
    std::uniform_int_distribution<std::size_t> grpDist(0, groups.size() - 1);
    std::uniform_int_distribution<int> gradeDist(2, 5);

    for (std::size_t i = 0; i < count; ++i) {
        Student st;
        st.fullName = lastNames[lnDist(gen)] + " " + firstNames[fnDist(gen)] + " " + midNames[mnDist(gen)] + " #" + std::to_string(i + 1);
        st.group = groups[grpDist(gen)];

        for (int sem = 1; sem <= 3; ++sem) {
            for (const auto& subj : subjects) {
                st.sessionResults.push_back({sem, subj, gradeDist(gen)});
            }
        }
        students.push_back(std::move(st));
    }
    return students;
}

std::vector<Student> filterSingleThreaded(
    const std::vector<Student>& students,
    const std::string& targetGroup,
    int targetSemester
) {
    std::vector<Student> result;
    for (const auto& st : students) {
        if (receivesScholarship(st, targetGroup, targetSemester)) {
            result.push_back(st);
        }
    }
    return result;
}

std::vector<Student> filterMultiThreaded(
    const std::vector<Student>& students,
    const std::string& targetGroup,
    int targetSemester,
    std::size_t numThreads
) {
    if (students.empty()) return {};
    numThreads = std::max<std::size_t>(1, std::min(numThreads, students.size()));

    std::vector<std::vector<Student>> localResults(numThreads);
    std::vector<std::thread> threads;
    threads.reserve(numThreads);

    std::size_t chunkSize = students.size() / numThreads;
    std::size_t remainder = students.size() % numThreads;

    std::size_t startIdx = 0;
    for (std::size_t t = 0; t < numThreads; ++t) {
        std::size_t endIdx = startIdx + chunkSize + (t < remainder ? 1 : 0);
        threads.emplace_back([&, t, startIdx, endIdx]() {
            for (std::size_t i = startIdx; i < endIdx; ++i) {
                if (receivesScholarship(students[i], targetGroup, targetSemester)) {
                    localResults[t].push_back(students[i]);
                }
            }
        });
        startIdx = endIdx;
    }

    for (auto& th : threads) {
        th.join();
    }

    std::vector<Student> merged;
    for (auto& part : localResults) {
        merged.insert(
            merged.end(),
            std::make_move_iterator(part.begin()),
            std::make_move_iterator(part.end())
        );
    }
    return merged;
}