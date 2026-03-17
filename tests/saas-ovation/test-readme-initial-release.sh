#!/usr/bin/env bash
set -u

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"

PASS=0
FAIL=0

TMP_DIR="/tmp/saas_ovation_qa"
mkdir -p "$TMP_DIR"

note() {
  echo "[INFO] $1"
}

pass() {
  echo "[PASS] $1"
  PASS=$((PASS + 1))
}

fail() {
  echo "[FAIL] $1"
  FAIL=$((FAIL + 1))
}

request() {
  local method="$1"
  local path="$2"
  local body="$3"
  local out="$4"
  local status
  status=$(curl -sS -o "$out" -w "%{http_code}" -X "$method" "${BASE_URL}${path}" -H "content-type: application/json" -d "$body")
  echo "$status"
}

assert_status() {
  local tc="$1"
  local got="$2"
  local want="$3"
  if [[ "$got" == "$want" ]]; then
    pass "$tc status=$got"
  else
    fail "$tc expected status=$want got=$got"
  fi
}

assert_body_contains() {
  local tc="$1"
  local file="$2"
  local needle="$3"
  if grep -q "$needle" "$file"; then
    pass "$tc body contains '$needle'"
  else
    fail "$tc body missing '$needle'"
  fi
}

extract_json_value() {
  local file="$1"
  local key="$2"
  sed -n "s/.*\"${key}\":\"\([^\"]*\)\".*/\1/p" "$file" | head -n 1
}

note "TC-R8-001 register member m1 under tenant t1"
status=$(request POST "/tenants/t1/team-members" '{"tenantId":"t1","teamMemberId":"m1"}' "$TMP_DIR/register.json")
if [[ "$status" == "200" || "$status" == "409" ]]; then
  pass "TC-R8-001 register member idempotent-or-success"
else
  fail "TC-R8-001 expected 200/409 got $status"
fi

note "TC-R1-001 create product"
status=$(request POST "/products" '{"tenantId":"t1","name":"QA Product","description":"README validation"}' "$TMP_DIR/product.json")
assert_status "TC-R1-001" "$status" "200"
PRODUCT_ID=$(extract_json_value "$TMP_DIR/product.json" "productId")

note "TC-R2-001 add backlog item"
status=$(request POST "/products/${PRODUCT_ID}/backlog-items" '{"tenantId":"t1","summary":"item","storyPoints":3,"priority":"high"}' "$TMP_DIR/item.json")
assert_status "TC-R2-001" "$status" "200"
assert_body_contains "TC-R2-001" "$TMP_DIR/item.json" '"state":"Planned"'
ITEM_ID=$(extract_json_value "$TMP_DIR/item.json" "backlogItemId")

note "TC-R4-001 create sprint"
status=$(request POST "/products/${PRODUCT_ID}/sprints" '{"tenantId":"t1","name":"Sprint 1","goal":"goal","startDate":"2026-03-17","endDate":"2026-03-31"}' "$TMP_DIR/sprint.json")
assert_status "TC-R4-001" "$status" "200"
SPRINT_ID=$(extract_json_value "$TMP_DIR/sprint.json" "sprintId")

note "TC-R5-001 schedule"
status=$(request POST "/products/${PRODUCT_ID}/sprints/${SPRINT_ID}/backlog-items/${ITEM_ID}/schedule" '{"tenantId":"t1","actorId":"m1"}' "$TMP_DIR/schedule.json")
assert_status "TC-R5-001" "$status" "200"
assert_body_contains "TC-R5-001" "$TMP_DIR/schedule.json" '"state":"Scheduled"'

note "TC-R6-001 commit"
status=$(request POST "/products/${PRODUCT_ID}/sprints/${SPRINT_ID}/backlog-items/${ITEM_ID}/commit" '{"tenantId":"t1","actorId":"m1"}' "$TMP_DIR/commit.json")
assert_status "TC-R6-001" "$status" "200"
assert_body_contains "TC-R6-001" "$TMP_DIR/commit.json" '"state":"Committed"'

note "TC-R7-001 done"
status=$(request POST "/products/${PRODUCT_ID}/sprints/${SPRINT_ID}/backlog-items/${ITEM_ID}/done" '{"tenantId":"t1","actorId":"m1"}' "$TMP_DIR/done.json")
assert_status "TC-R7-001" "$status" "200"
assert_body_contains "TC-R7-001" "$TMP_DIR/done.json" '"state":"Done"'

note "TC-R8-002 unregistered actor denied"
status=$(request POST "/products/${PRODUCT_ID}/sprints/${SPRINT_ID}/backlog-items/${ITEM_ID}/schedule" '{"tenantId":"t1","actorId":"m2"}' "$TMP_DIR/deny.json")
assert_status "TC-R8-002" "$status" "403"
assert_body_contains "TC-R8-002" "$TMP_DIR/deny.json" 'team-member-not-registered-under-tenant'

note "TC-DC-003 non-Fibonacci story points rejected"
status=$(request POST "/products/${PRODUCT_ID}/backlog-items" '{"tenantId":"t1","summary":"bad sp","storyPoints":4,"priority":"low"}' "$TMP_DIR/nonfib.json")
assert_status "TC-DC-003" "$status" "400"

note "TC-DC-004 invalid sprint dates rejected"
status=$(request POST "/products/${PRODUCT_ID}/sprints" '{"tenantId":"t1","name":"Bad Sprint","goal":"goal","startDate":"2026-04-10","endDate":"2026-04-01"}' "$TMP_DIR/baddates.json")
assert_status "TC-DC-004" "$status" "400"

note "TC-DC-001 cross-product schedule rejected"
status=$(request POST "/products" '{"tenantId":"t1","name":"P-A","description":"A"}' "$TMP_DIR/p_a.json")
assert_status "TC-DC-001 setup P-A" "$status" "200"
PA=$(extract_json_value "$TMP_DIR/p_a.json" "productId")
status=$(request POST "/products" '{"tenantId":"t1","name":"P-B","description":"B"}' "$TMP_DIR/p_b.json")
assert_status "TC-DC-001 setup P-B" "$status" "200"
PB=$(extract_json_value "$TMP_DIR/p_b.json" "productId")
status=$(request POST "/products/${PA}/backlog-items" '{"tenantId":"t1","summary":"x","storyPoints":1,"priority":"high"}' "$TMP_DIR/x_item.json")
assert_status "TC-DC-001 setup item" "$status" "200"
XITEM=$(extract_json_value "$TMP_DIR/x_item.json" "backlogItemId")
status=$(request POST "/products/${PB}/sprints" '{"tenantId":"t1","name":"x sprint","goal":"goal","startDate":"2026-04-11","endDate":"2026-04-20"}' "$TMP_DIR/x_sprint.json")
assert_status "TC-DC-001 setup sprint" "$status" "200"
XSPRINT=$(extract_json_value "$TMP_DIR/x_sprint.json" "sprintId")
status=$(request POST "/products/${PA}/sprints/${XSPRINT}/backlog-items/${XITEM}/schedule" '{"tenantId":"t1","actorId":"m1"}' "$TMP_DIR/cross.json")
assert_status "TC-DC-001" "$status" "400"

note "TC-DC-002 already-scheduled rejected"
status=$(request POST "/products" '{"tenantId":"t1","name":"P-C","description":"C"}' "$TMP_DIR/p_c.json")
assert_status "TC-DC-002 setup product" "$status" "200"
PC=$(extract_json_value "$TMP_DIR/p_c.json" "productId")
status=$(request POST "/products/${PC}/backlog-items" '{"tenantId":"t1","summary":"repeat","storyPoints":5,"priority":"high"}' "$TMP_DIR/r_item.json")
assert_status "TC-DC-002 setup item" "$status" "200"
RITEM=$(extract_json_value "$TMP_DIR/r_item.json" "backlogItemId")
status=$(request POST "/products/${PC}/sprints" '{"tenantId":"t1","name":"A","goal":"goal","startDate":"2026-05-01","endDate":"2026-05-10"}' "$TMP_DIR/r_s1.json")
assert_status "TC-DC-002 setup sprint A" "$status" "200"
RS1=$(extract_json_value "$TMP_DIR/r_s1.json" "sprintId")
status=$(request POST "/products/${PC}/sprints" '{"tenantId":"t1","name":"B","goal":"goal","startDate":"2026-05-11","endDate":"2026-05-20"}' "$TMP_DIR/r_s2.json")
assert_status "TC-DC-002 setup sprint B" "$status" "200"
RS2=$(extract_json_value "$TMP_DIR/r_s2.json" "sprintId")
status=$(request POST "/products/${PC}/sprints/${RS1}/backlog-items/${RITEM}/schedule" '{"tenantId":"t1","actorId":"m1"}' "$TMP_DIR/r_first.json")
assert_status "TC-DC-002 setup first schedule" "$status" "200"
status=$(request POST "/products/${PC}/sprints/${RS2}/backlog-items/${RITEM}/schedule" '{"tenantId":"t1","actorId":"m1"}' "$TMP_DIR/r_second.json")
assert_status "TC-DC-002" "$status" "409"

note "TC-R3-001 state progression evidence"
assert_body_contains "TC-R3-001 planned" "$TMP_DIR/item.json" '"state":"Planned"'
assert_body_contains "TC-R3-001 scheduled" "$TMP_DIR/schedule.json" '"state":"Scheduled"'
assert_body_contains "TC-R3-001 committed" "$TMP_DIR/commit.json" '"state":"Committed"'
assert_body_contains "TC-R3-001 done" "$TMP_DIR/done.json" '"state":"Done"'

note "TC-R3-002 removed transition capability check"
status=$(curl -sS -o "$TMP_DIR/unknown_removed_route.json" -w "%{http_code}" "${BASE_URL}/products/${PRODUCT_ID}/backlog-items/${ITEM_ID}/remove")
if [[ "$status" == "404" || "$status" == "405" ]]; then
  fail "TC-R3-002 removed transition endpoint not available"
else
  pass "TC-R3-002 endpoint exists (status=$status)"
fi

echo "SUMMARY pass=$PASS fail=$FAIL"
if [[ "$FAIL" -gt 0 ]]; then
  exit 1
fi
