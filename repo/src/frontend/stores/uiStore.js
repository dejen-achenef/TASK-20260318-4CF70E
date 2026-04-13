import { reactive } from "vue";

const state = reactive({
  toasts: [],
  confirm: {
    visible: false,
    title: "",
    message: "",
    confirmText: "Confirm",
    resolve: null,
  },
});

export function useUiStore() {
  function toast(type, message) {
    const id = Date.now() + Math.random();
    state.toasts.push({ id, type, message });
    setTimeout(() => {
      state.toasts = state.toasts.filter((t) => t.id !== id);
    }, 3500);
  }

  function success(message) {
    toast("success", message);
  }

  function error(message) {
    toast("error", message);
  }

  function info(message) {
    toast("info", message);
  }

  function askConfirm(title, message, confirmText = "Confirm") {
    return new Promise((resolve) => {
      state.confirm.visible = true;
      state.confirm.title = title;
      state.confirm.message = message;
      state.confirm.confirmText = confirmText;
      state.confirm.resolve = resolve;
    });
  }

  function closeConfirm(confirmed) {
    const resolver = state.confirm.resolve;
    state.confirm.visible = false;
    state.confirm.title = "";
    state.confirm.message = "";
    state.confirm.confirmText = "Confirm";
    state.confirm.resolve = null;
    if (resolver) resolver(confirmed);
  }

  return {
    state,
    toast,
    success,
    error,
    info,
    askConfirm,
    closeConfirm,
  };
}
