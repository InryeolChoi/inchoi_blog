(function () {
  "use strict";

  function renameCategory(id, name, onSaved) {
    var dialog = document.createElement("dialog");
    dialog.className = "category-rename-dialog";
    dialog.setAttribute("aria-labelledby", "category-rename-title");
    dialog.innerHTML = `
      <form>
        <h2 id="category-rename-title">분류 이름 수정</h2>
        <label for="category-rename-name">분류 이름</label>
        <input id="category-rename-name" required autofocus>
        <p role="alert"></p>
        <div class="category-rename-actions">
          <button class="new-here" type="button">취소</button>
          <button class="new-here" type="submit">저장</button>
        </div>
      </form>`;

    var form = dialog.querySelector("form");
    var input = form.querySelector("input");
    var error = form.querySelector("[role=alert]");
    var cancel = form.querySelector("button[type=button]");
    var save = form.querySelector("button[type=submit]");
    input.value = name;
    cancel.addEventListener("click", function () { dialog.close(); });
    dialog.addEventListener("cancel", function (event) {
      if (save.disabled) event.preventDefault();
    });
    dialog.addEventListener("close", function () { dialog.remove(); });
    input.addEventListener("input", function () {
      input.setCustomValidity("");
      error.textContent = "";
    });

    form.addEventListener("submit", async function (event) {
      event.preventDefault();
      if (save.disabled) return;
      var nextName = input.value.trim();
      if (!nextName) {
        input.setCustomValidity("분류 이름을 입력해 주세요.");
        input.reportValidity();
        return;
      }
      error.textContent = "";
      save.disabled = cancel.disabled = input.readOnly = true;
      save.textContent = "저장 중…";
      try {
        var response = await fetch("/api/admin/categories/" + id, {
          method: "PATCH",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ name: nextName }),
        });
        if (!response.ok) {
          var data = await response.json().catch(function () { return {}; });
          error.textContent = data.error || "분류 이름을 저장하지 못했습니다.";
          return;
        }
      } catch (_) {
        error.textContent = "서버에 연결하지 못했습니다. 다시 시도해 주세요.";
        return;
      } finally {
        save.disabled = cancel.disabled = input.readOnly = false;
        save.textContent = "저장";
      }
      dialog.close();
      onSaved();
    });

    document.body.appendChild(dialog);
    dialog.showModal();
    input.select();
  }

  window.blogRenameCategory = renameCategory;
  var button = document.getElementById("category-rename");
  if (button) {
    button.addEventListener("click", function () {
      renameCategory(button.dataset.categoryId, button.dataset.categoryName, function () {
        window.location.reload();
      });
    });
    button.hidden = false;
  }
})();
