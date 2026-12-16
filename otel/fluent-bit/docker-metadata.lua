function add_meta(tag, ts, record)
  local id = string.match(tag, "containers%.(%x+)")
  if id then record["container_id"] = string.sub(id, 1, 12) end
  return 1, ts, record
end
