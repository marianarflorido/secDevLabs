import React, { useState } from "react";
import FormButton from "../buttons/FormButton";
import FormInput from "../inputs/FormInput";
import FormTitle from "../titles/FormTitle";
import BoxError from "../error/BoxError";

// Importe o novo serviço
import { RecoveryRequestService } from "../../services/requests";

const FormRecovery = () => {
  const [login, setLogin] = useState("");
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const [isSubmitted, setIsSubmitted] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError("");
    setMessage("");

    if (!login) {
      setError("Login is required.");
      return;
    }

    try {
      const response = await RecoveryRequestService({ login });
      
      if (response.message === "E-mail de recuperação enviado. Verifique sua caixa de entrada.") {
        setMessage(response.message);
        setIsSubmitted(true); // Trava o formulário após o envio bem-sucedido
      } else {
        setError(response.message || "An unknown error occurred.");
      }
    } catch (err) {
      setError("Failed to connect to the server. Please try again later.");
    }
  };

  return (
    <form method="POST" onSubmit={handleSubmit}>
      <FormTitle title="Password Recovery" />
      
      {error && <BoxError message={error} />}
      {message && <div style={{ color: "green", marginBottom: "10px", textAlign: "center" }}>{message}</div>} 

      <p style={{ textAlign: 'center', margin: '10px 0', color: '#666' }}>
        Enter your login, and we will send a recovery link to your registered email address.
      </p>

      <FormInput 
        placeholder="login" 
        type="text" 
        setValue={setLogin} 
        disabled={isSubmitted}
      />

      <FormButton 
        type="submit" 
        text={isSubmitted ? "Email Sent" : "Send Recovery Email"} 
        disabled={isSubmitted}
      />
    </form>
  );
};

export default FormRecovery;
