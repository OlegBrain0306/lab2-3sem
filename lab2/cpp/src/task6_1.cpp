#include "tasks.h"

#include <iomanip>
#include <istream>
#include <ostream>
#include <stdexcept>

#include "array.h"
#include "hash_table.h"

namespace {
void measure(std::ostream& output, const Array& keys, Probing probing, int count) {
    HashTable<int> table(probing);
    std::string key;
    for (int i = 0; i < count; ++i) {
        keys.get(i, key);
        table.put(key, i);
    }
    // Сохраняем число проб вставки, включая перенос при расширении
    const auto insertion = table.probeCount();
    table.resetProbeCount();
    for (int i = 0; i < count; ++i) {
        keys.get(i, key);
        if (!table.find(key)) throw std::logic_error("benchmark key is missing");
    }
    // Начинаем замер промахов с нулевого счётчика
    const auto hits = table.probeCount();
    table.resetProbeCount();
    for (int i = 0; i < count; ++i) {
        if (table.find("missing_" + std::to_string(i))) {
            throw std::logic_error("unexpected benchmark key");
        }
    }
    output << count << ',' << (probing == Probing::Linear ? "linear" : "double") << ','
           << static_cast<double>(insertion) / count << ','
           << static_cast<double>(hits) / count << ','
           << static_cast<double>(table.probeCount()) / count << '\n';
}
}

void benchmark(std::istream&, std::ostream& output) {
    constexpr int sizes[] = {192, 768, 3072};
    Array keys;
    for (int i = 0; i < sizes[2]; ++i) keys.push("employee_" + std::to_string(i));
    output << "n,method,insert_probes,hit_probes,miss_probes\n";
    output << std::fixed << std::setprecision(3);
    for (int n : sizes) {
        measure(output, keys, Probing::Linear, n);
        measure(output, keys, Probing::DoubleHash, n);
    }
}
