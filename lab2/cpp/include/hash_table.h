#pragma once

#include <cstddef>
#include <cstdint>
#include <memory>
#include <string>

enum class Probing { Linear, DoubleHash };

template <class Value>
class HashTable {
public:
    explicit HashTable(Probing method = Probing::DoubleHash);

    Value* find(const std::string& key);
    void put(const std::string& key, const Value& value);
    bool erase(const std::string& key);

    std::size_t probeCount() const;
    void resetProbeCount();

private:
    enum class State { Empty, Full, Deleted };
    struct Slot {
        std::string key;
        Value value{};
        State state = State::Empty;
    };

    struct Location {
        std::size_t index;
        bool found;
    };

    Probing method;
    std::size_t capacity = 8;
    std::size_t size = 0;      // Только действующие ключи
    std::size_t occupied = 0;  // Ячейки Full и Deleted
    std::size_t probes = 0;
    std::unique_ptr<Slot[]> slots;

    static std::uint64_t hash(const std::string& key);
    Location locate(const std::string& key);
    void store(Location place, const std::string& key, const Value& value);
    void rehash(std::size_t newCapacity);
};
