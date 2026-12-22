package identityredis

// The keys derived inside these scripts share the "identity:refresh:" prefix
// with refreshKeyBase. They are built at runtime because the session and user
// identifiers are only known after reading the token hash, which cannot be
// declared in KEYS for a single non-clustered Redis instance.

const createScript = `
local ttl = tonumber(ARGV[9])
local max_sessions = tonumber(ARGV[11]) or 0
local base = ARGV[13]
local evicted_count = 0
local evicted = {}

-- Enforce the per-user cap before adding the new session. Members whose
-- session hash has expired are pruned so a stale SET entry cannot inflate the
-- count. When over the cap, evict least-recently-used sessions one at a time
-- until adding this one keeps the user at the cap.
if max_sessions > 0 then
	local active = {}
	local ids = redis.call('SMEMBERS', KEYS[3])
	for _, sid in ipairs(ids) do
		local token_hash = redis.call('GET', base .. 'session:' .. sid)
		if token_hash then
			local raw = redis.call('HGET', base .. 'token:' .. token_hash, 'last_used_ms')
			local used = 0
			if raw then
				used = tonumber(raw) or 0
			end
			active[#active + 1] = {sid = sid, hash = token_hash, used = used}
		else
			redis.call('SREM', KEYS[3], sid)
		end
	end

	while #active >= max_sessions do
		local victim = 1
		for i = 2, #active do
			if active[i].used < active[victim].used then
				victim = i
			end
		end
		local chosen = table.remove(active, victim)
		local victim_key = base .. 'token:' .. chosen.hash
		local details = redis.call('HMGET', victim_key,
			'tenant_id', 'created_at', 'last_used_at', 'user_agent', 'ip')
		redis.call('SET', base .. 'used:' .. chosen.hash, chosen.sid, 'PX', ttl)
		redis.call('DEL', victim_key)
		redis.call('DEL', base .. 'session:' .. chosen.sid)
		redis.call('SREM', KEYS[3], chosen.sid)
		evicted_count = evicted_count + 1
		if evicted_count == 1 then
			evicted = {
				chosen.sid,
				details[1] or '',
				details[2] or '',
				details[3] or '',
				details[4] or '',
				details[5] or '',
			}
		end
	end
end

redis.call('HSET', KEYS[1],
	'session_id', ARGV[1],
	'user_id', ARGV[2],
	'tenant_id', ARGV[3],
	'created_at', ARGV[4],
	'last_used_at', ARGV[5],
	'last_used_ms', ARGV[12],
	'user_agent', ARGV[6],
	'ip', ARGV[7],
	'auth_version', ARGV[8])
redis.call('PEXPIRE', KEYS[1], ttl)
redis.call('SET', KEYS[2], ARGV[10], 'PX', ttl)
redis.call('SADD', KEYS[3], ARGV[1])
redis.call('PEXPIRE', KEYS[3], ttl)

if evicted_count == 0 then
	return {'ok', '0'}
end
return {'ok', tostring(evicted_count),
	evicted[1], evicted[2], evicted[3], evicted[4], evicted[5], evicted[6]}
`

const rotateScript = `
local ttl = tonumber(ARGV[4])
local data = redis.call('HGETALL', KEYS[1])
if #data == 0 then
	local reused = redis.call('GET', ARGV[1] .. 'used:' .. ARGV[2])
	if reused then
		local current = redis.call('GET', ARGV[1] .. 'session:' .. reused)
		if current then
			redis.call('DEL', ARGV[1] .. 'token:' .. current)
		end
		redis.call('DEL', ARGV[1] .. 'session:' .. reused)
		return {'reused', reused}
	end
	return {'missing'}
end

local h = {}
for i = 1, #data, 2 do
	h[data[i]] = data[i + 1]
end

local sid = h['session_id']
local uid = h['user_id']
local newKey = ARGV[1] .. 'token:' .. ARGV[3]

redis.call('HSET', newKey,
	'session_id', sid,
	'user_id', uid,
	'tenant_id', h['tenant_id'] or '',
	'created_at', h['created_at'] or '',
	'last_used_at', ARGV[5],
	'last_used_ms', ARGV[6],
	'user_agent', h['user_agent'] or '',
	'ip', h['ip'] or '',
	'auth_version', h['auth_version'] or '0')
redis.call('PEXPIRE', newKey, ttl)
redis.call('SET', ARGV[1] .. 'used:' .. ARGV[2], sid, 'PX', ttl)
redis.call('DEL', KEYS[1])
redis.call('SET', ARGV[1] .. 'session:' .. sid, ARGV[3], 'PX', ttl)
redis.call('SADD', ARGV[1] .. 'user:' .. uid, sid)
redis.call('PEXPIRE', ARGV[1] .. 'user:' .. uid, ttl)

return {'ok', sid, uid, h['tenant_id'] or '', h['created_at'] or '', ARGV[5], h['user_agent'] or '', h['ip'] or '', h['auth_version'] or '0'}
`

const revokeScript = `
local ttl = tonumber(ARGV[3])
local data = redis.call('HGETALL', KEYS[1])
if #data == 0 then
	local reused = redis.call('GET', ARGV[2] .. 'used:' .. ARGV[1])
	if reused then
		return {'reused'}
	end
	return {'missing'}
end

local h = {}
for i = 1, #data, 2 do
	h[data[i]] = data[i + 1]
end

local sid = h['session_id']
local uid = h['user_id']

redis.call('SET', ARGV[2] .. 'used:' .. ARGV[1], sid, 'PX', ttl)
redis.call('DEL', KEYS[1])
redis.call('DEL', ARGV[2] .. 'session:' .. sid)
redis.call('SREM', ARGV[2] .. 'user:' .. uid, sid)
return {'ok'}
`

const revokeAllScript = `
local ttl = tonumber(ARGV[2])
local ids = redis.call('SMEMBERS', KEYS[1])
for _, sid in ipairs(ids) do
	local hash = redis.call('GET', ARGV[1] .. 'session:' .. sid)
	if hash then
		redis.call('SET', ARGV[1] .. 'used:' .. hash, sid, 'PX', ttl)
		redis.call('DEL', ARGV[1] .. 'token:' .. hash)
		redis.call('DEL', ARGV[1] .. 'session:' .. sid)
	end
end
redis.call('DEL', KEYS[1])
return #ids
`

const revokeSessionScript = `
local ttl = tonumber(ARGV[4])
local hash = redis.call('GET', KEYS[1])
if not hash then
	return {'missing'}
end

local uid = redis.call('HGET', ARGV[1] .. 'token:' .. hash, 'user_id')
if uid ~= ARGV[2] then
	return {'forbidden'}
end

redis.call('SET', ARGV[1] .. 'used:' .. hash, ARGV[3], 'PX', ttl)
redis.call('DEL', ARGV[1] .. 'token:' .. hash)
redis.call('DEL', KEYS[1])
redis.call('SREM', KEYS[2], ARGV[3])
return {'ok'}
`

const listScript = `
local ids = redis.call('SMEMBERS', KEYS[1])
local out = {}
for _, sid in ipairs(ids) do
	local hash = redis.call('GET', ARGV[1] .. 'session:' .. sid)
	if hash then
		local data = redis.call('HMGET', ARGV[1] .. 'token:' .. hash,
			'tenant_id', 'created_at', 'last_used_at', 'user_agent', 'ip')
		if data[1] then
			out[#out + 1] = {
				sid,
				data[1] or '',
				data[2] or '',
				data[3] or '',
				data[4] or '',
				data[5] or '',
			}
		end
	end
end
return out
`
