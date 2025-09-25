// FormRegister.jsx

import React, { useState } from "react";
import FormTitle from "../titles/FormTitle";
import FormInput from "../inputs/FormInput";
import FormButton from "../buttons/FormButton";
import BoxError from "../error/BoxError";
import FormRegisterEmail from "./FormRegisterEmail";
// Importe o novo serviço
import { SendRegistrationRequest } from "../../services/requests";

const FormRegister = () => {
  const [state, setState] = useState("register");
  const [login, setLogin] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [repeatPassword, setRepeatPassword] = useState("");
  const [registerStatus, setRegisterStatus] = useState(true);
  const [message, setMessage] = useState("");

  const nextStep = async (e) => {
    e.preventDefault();
    setRegisterStatus(true);
    setMessage("");

    if (!login || !email || !password || !repeatPassword) {
      setMessage("All fields are required.");
      setRegisterStatus(false);
      return;
    }

    if (password !== repeatPassword) {
      setMessage("Passwords do not match");
      setRegisterStatus(false);
      return;
    }

    try {
      // Chama a API para verificar o usuário e enviar o token
      const response = await SendRegistrationRequest({ login, email, password });

      if (response.message === "Confirmation token sent to your email") {
        // Se deu tudo certo, avança para a próxima etapa
        setState("confirmEmail"); // Nome de estado mais claro
      } else {
        // Se o usuário já existe ou outro erro ocorreu
        setMessage(response.message || "An error occurred.");
        setRegisterStatus(false);
      }
    } catch (error) {
      setMessage("Failed to connect to the server.");
      setRegisterStatus(false);
    }
  };

  return (
    <div>
      {state === "register" ? (
        <form method="POST" onSubmit={nextStep}>
          <FormTitle title="Register" />

          {!registerStatus && message && <BoxError message={message} />}

          <FormInput placeholder="login" type="text" setValue={setLogin} />
          <FormInput placeholder="email" type="email" setValue={setEmail} />
          <FormInput
            placeholder="password"
            type="password"
            setValue={setPassword}
          />
          <FormInput
            placeholder="repeat password"
            type="password"
            setValue={setRepeatPassword}
          />

          <FormButton type="submit" text="Next" />
        </form>
      ) : (
        <FormRegisterEmail
          login={login} // Passa o login para a próxima etapa
          setMessage={setMessage}
          setRegisterStatus={setRegisterStatus}
          setState={setState}
        />
      )}
    </div>
  );
};

export default FormRegister;