#include "tasks.h"

#include <istream>
#include <memory>
#include <ostream>
#include <stdexcept>

#include "array.h"
#include "hash_table.h"
#include "queue.h"

namespace {
struct Employee {
    int manager = -1;
    int pending = 0;
    int subordinates = 0;
};
}

void employees(std::istream& input, std::ostream& output) {
    int pairs;
    if (!(input >> pairs) || pairs < 0) throw std::runtime_error("invalid number of pairs");

    HashTable<int> indices;
    Array names;
    auto staff = std::make_unique<Employee[]>(static_cast<std::size_t>(pairs) * 2);
    // Хеш-таблица сопоставляет имя индексу в staff
    auto idOf = [&](const std::string& name) {
        if (const int* id = indices.find(name)) return *id;
        const int id = names.length();
        names.push(name);
        indices.put(name, id);
        return id;
    };

    for (int i = 0; i < pairs; ++i) {
        std::string person, manager;
        if (!(input >> person >> manager)) throw std::runtime_error("missing employee pair");
        const int child = idOf(person);
        const int parent = idOf(manager);
        int& assigned = staff[child].manager;
        if (assigned >= 0 && assigned != parent) throw std::runtime_error("multiple managers");
        if (assigned == -1) {
            assigned = parent;
            if (child != parent) ++staff[parent].pending;
        }
    }

    // Начинаем с сотрудников без подчинённых
    Queue ready;
    for (int i = 0; i < names.length(); ++i) {
        if (staff[i].pending == 0) ready.push(std::to_string(i));
    }
    int processed = 0;
    std::string token;
    while (ready.pop(token)) {
        const int id = std::stoi(token);
        const int parent = staff[id].manager;
        ++processed;
        if (parent == -1 || parent == id) continue;
        // Передаём руководителю сотрудника и всех его подчинённых
        staff[parent].subordinates += staff[id].subordinates + 1;
        if (--staff[parent].pending == 0) ready.push(std::to_string(parent));
    }
    if (processed != names.length()) throw std::runtime_error("management cycle");

    names.sort();
    for (int i = 0; i < names.length(); ++i) {
        names.get(i, token);
        if (i > 0) output << ", ";
        output << token << '-' << staff[*indices.find(token)].subordinates;
    }
    output << '\n';
}
