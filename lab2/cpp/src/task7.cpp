#include "tasks.h"

#include <istream>
#include <ostream>
#include <stdexcept>

#include "dlist.h"
#include "hash_table.h"
#include "lru_entry.h"

namespace {
class LRUCache {
public:
    explicit LRUCache(int capacity) : capacity(capacity) {}

    void set(const std::string& key, const std::string& value) {
        if (capacity == 0) return;
        if (LruEntry* entry = index.find(key)) {
            entry->value = value;
            order.moveToTail(entry->node);
            return;
        }
        // В голове списка находится самый давно использованный ключ
        if (order.length() == capacity) {
            std::string oldest;
            order.delHead(oldest);
            index.erase(oldest);
        }
        index.put(key, {value, order.pushTail(key)});
    }

    std::string get(const std::string& key) {
        LruEntry* entry = index.find(key);
        if (!entry) return "-1";
        // Успешное чтение делает ключ самым недавно использованным
        order.moveToTail(entry->node);
        return entry->value;
    }

private:
    int capacity;
    DList order;
    HashTable<LruEntry> index;
};
}

void runCache(std::istream& input, std::ostream& output) {
    int capacity, queries;
    if (!(input >> capacity >> queries) || capacity < 0 || queries < 0) {
        throw std::runtime_error("invalid capacity or query count");
    }
    LRUCache cache(capacity);
    bool wrote = false;
    for (int i = 0; i < queries; ++i) {
        std::string command, key, value;
        if (!(input >> command >> key)) throw std::runtime_error("missing cache query");
        if (command == "SET" && input >> value) {
            cache.set(key, value);
        } else if (command == "GET") {
            if (wrote) output << ' ';
            output << cache.get(key);
            wrote = true;
        } else {
            throw std::runtime_error("invalid cache query");
        }
    }
    output << '\n';
}
