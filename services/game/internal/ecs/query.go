package ecs

import (
	"code.haedhutner.dev/mvv/LastMUD/services/game/internal/gameutils"
	"iter"
)

func IterateEntitiesWithComponent[T Component](world *World) iter.Seq[Entity] {
	storage := GetComponentStorage[T](world)

	return storage.Entities()
}

func QueryEntitiesWithComponent[T Component](world *World, query func(comp T) bool) iter.Seq[Entity] {
	storage := GetComponentStorage[T](world)

	return storage.queryComponents(func(comp Component) bool {
		val, ok := comp.(T)

		// Cast unsuccessful, assume failure
		if !ok {
			return false
		}

		return query(val)
	})
}

func QueryFirstEntityWithComponent[T Component](world *World, query func(comp T) bool) Entity {
	for entity := range QueryEntitiesWithComponent(world, query) {
		return entity
	}

	return NilEntity()
}

func FindEntitiesWithComponents(world *World, componentTypes ...ComponentType) (entities []Entity) {
	entities = []Entity{}

	isFirst := true

	for _, compType := range componentTypes {
		// If we've gone through at least one component, and we have an empty result already, return it
		if !isFirst && len(entities) == 0 {
			return
		}

		storage, ok := world.componentsByType[compType]

		// If we can't find the storage for this component, then it hasn't been used yet.
		// Therefore, no entity could have all components requested. Return empty.
		if !ok {
			return []Entity{}
		}

		// For the first component, simply add all entities to the array
		if isFirst {
			for entity := range storage.Entities() {
				entities = append(entities, entity)
			}

			isFirst = false
			continue
		}

		// For later components, intersect
		entities = gameutils.IntersectSliceWithIterator(entities, storage.Entities())
	}

	return entities
}

type ComponentTypeMap map[ComponentType]Component

func FetchComponentsOfEntity(w *World, e Entity, compType ...ComponentType) (res ComponentTypeMap) {
	res = ComponentTypeMap{}

	for _, c := range compType {
		cStorage := GetComponentStorageByType(w, c)
		comp, ok := cStorage.Get(e)

		if !ok {
			continue
		}

		res[c] = comp
	}

	return
}

type Query struct {
	world *World

	result map[Entity]ComponentTypeMap
}

func QueryForComponents(w *World, componentTypes ...ComponentType) (res *Query) {
	res = &Query{
		world:  w,
		result: make(map[Entity]ComponentTypeMap),
	}

	entities := FindEntitiesWithComponents(w, componentTypes...)

	for _, e := range entities {
		res.result[e] = FetchComponentsOfEntity(w, e, componentTypes...)
	}

	return res
}

func (q *Query) Filter(filter func(e Entity, components ComponentTypeMap) bool) (res *Query) {
	res = &Query{
		world:  q.world,
		result: make(map[Entity]ComponentTypeMap),
	}

	for e, c := range q.result {
		if filter(e, c) {
			res.result[e] = c
		}
	}

	return res
}

func (q *Query) ForEach(callback func(e Entity, components ComponentTypeMap)) (res *Query) {
	for e, c := range q.result {
		callback(e, c)
	}

	return res
}

func (q *Query) Any() (e Entity, components ComponentTypeMap) {
	for e, comps := range q.result {
		return e, comps
	}

	return
}

func (q *Query) All() map[Entity]ComponentTypeMap {
	return q.result
}
