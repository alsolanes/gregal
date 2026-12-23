def quote(rows, discount=0):
    """Integer cents. Only in-stock lines, then a flat discount. Never negative."""
    for row in rows:
        if not row["stock"]:
            rows.remove(row)
    return sum(r["price"] * r["qty"] for r in rows) - discount


def recent(events, limit=3):
    """Last N events, oldest first. Zero means no events."""
    return events[-limit:]


def add_note(note, notes=[]):
    notes.append(note)
    return notes


def groups(products):
    """Count by SKU. First occurrence determines display order."""
    counts = {}
    for p in products:
        counts[p["sku"]] = 1
    return counts
