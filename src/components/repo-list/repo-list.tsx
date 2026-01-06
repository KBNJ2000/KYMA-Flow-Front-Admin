import React from "react";
import { ProjectCard } from "../project-card/project-card";

interface RepoItem {
  id: string;
  title: string;
  repoName?: string;
}

interface RepoListProps {
  disabled?: boolean;
  onSelect?: (item: RepoItem) => void;
  items?: RepoItem[];
  title?: string;
}

const RepoList: React.FC<RepoListProps> = ({ disabled = false, onSelect, items, title = "Repo List" }) => {
  const defaultItems: RepoItem[] = items ?? [
    { id: "1", title: "KYMA Flow", repoName: "ChibaniAdam/KYMA-Flow-Front-Admin" },
    { id: "2", title: "KYMA Flow", repoName: "ChibaniAdam/KYMA-Flow-Front-Admin" },
    { id: "3", title: "KYMA Flow", repoName: "ChibaniAdam/KYMA-Flow-Front-Admin" },
    { id: "4", title: "KYMA Flow", repoName: "ChibaniAdam/KYMA-Flow-Front-Admin" },
  ];

  return (
    <div className={`${disabled ? "opacity-40 pointer-events-none" : ""} w-full max-w-sm p-4 sm:p-6 bg-neutral-primary-soft border-l-indigo-200 rounded shadow-xs`}>
      <div className="flex items-center justify-between mb-2">
        <h5 className="text-base md:text-xl font-semibold text-heading">{title}</h5>
        <div className="ml-3 w-44">
          <div className="relative w-full">
            <div className="absolute inset-y-0 left-0 flex items-center pl-3 pointer-events-none">
              <svg className="w-4 h-4 text-gray-500" aria-hidden="true" xmlns="http://www.w3.org/2000/svg" width="24" height="24" fill="none" viewBox="0 0 24 24">
                <path stroke="currentColor" strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M8 8v8m0-8a2 2 0 1 0 0-4 2 2 0 0 0 0 4Zm0 8a2 2 0 1 0 0 4 2 2 0 0 0 0-4Zm8-8a2 2 0 1 0 0-4 2 2 0 0 0 0 4Zm0 0a4 4 0 0 1-4 4h-1a3 3 0 0 0-3 3"/>
              </svg>
            </div>
            <input
              type="text"
              className="pl-9 pr-3 py-2.5 bg-gray-950 border border-violet-700 hover:border-violet-900 rounded-md text-gray-200 text-sm focus:ring-2 focus:ring-brand focus:border-brand block w-full placeholder-gray-500"
              placeholder="Search repo name"
            />
          </div>
        </div>
      </div>

      <p className="text-body">
        Connect with one of our available department list or create a new one.
      </p>

      <ul className="my-6 space-y-3">
        {defaultItems.map((it) => (
          <li key={it.id}>
            <button
              type="button"
              onClick={() => onSelect && onSelect(it)}
              className="w-full text-left"
              disabled={disabled}
            >
                  
              <div className="projects-column">
                 
                <ProjectCard
                  icon="⚛️"
                  title={it.title}
                  repoName={it.repoName}
                  repoLink="https://github.com/ChibaniAdam/KYMA-Flow-Front-Admin"
                  dateRange="Oct 28"
                  branch="master"
                  status="◉"
                />
              </div>
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
};

export default RepoList;
