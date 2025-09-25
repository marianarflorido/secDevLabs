export async function QuestionsService(data, setQuestions) {
  const url = `${process.env.REACT_APP_API_ENDPOINT}/userinfo`;
  return fetch(url, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(data),
  })
    .then((res) => res.json())
    .then((response) => {
      if (response.message) {
        setQuestions([]);
      } else {
        setQuestions([response.firstQuestion, response.secondQuestion]);
      }
      return response;
    });
}

export async function LoginService(data) {
  const url = `${process.env.REACT_APP_API_ENDPOINT}/login`;
  return fetch(url, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(data),
  }).then((response) => {
    if (response.status === 200) {
      return response.json();
    } else {
      return null;
    }
  });
}

// NOVO: Este serviço inicia o registro e dispara o envio do e-mail.
export async function SendRegistrationRequest(data) {
  // O 'data' deve conter { login, email, password }
  const url = `${process.env.REACT_APP_API_ENDPOINT}/register`;
  return fetch(url, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(data),
  }).then((res) => res.json());
}


// Este serviço agora é usado para confirmar o registro com o token.
export async function ConfirmRegisterService(data) {
  // O 'data' deve conter { login, token }
  const url = `${process.env.REACT_APP_API_ENDPOINT}/register/confirm`;
  return fetch(url, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(data),
  }).then((res) => res.json());
}

export async function RegisterService(data) {
  const url = `${process.env.REACT_APP_API_ENDPOINT}/register`;
  return fetch(url, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(data),
  }).then((res) => res.json());
}

export async function RecoveryRequestService(data) {
  // 'data' deve conter { login }
  const url = `${process.env.REACT_APP_API_ENDPOINT}/recovery-request`;
  return fetch(url, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(data),
  }).then((res) => res.json());
}

export async function ResetService(data) {
  const url = `${process.env.REACT_APP_API_ENDPOINT}/recovery`;
  return fetch(url, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(data),
  })
    .then((res) => res.json())
    .then((response) => response.token);
}

export async function ResetPasswordService(data) {
  const url = `${process.env.REACT_APP_API_ENDPOINT}/reset`;
  return fetch(url, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      //Authorization: "Bearer " + token,
    },
    body: JSON.stringify(data),
  })
    .then((res) => res.json())
    .then((response) => response);
}
